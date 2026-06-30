"""记忆存储 + 检索 + 降级逻辑。

对应需求：REQ-0104
对应评测：EVAL-028（降级）/EVAL-029（不确定）/EVAL-030（删除）
设计原则：
- P10 硬解耦：VectorStore故障时降级到工作记忆
- 硬规则#39：删除需人类确认，AI不直接执行
- 硬规则#53：错误响应结构化
"""

from dataclasses import dataclass, field
from datetime import datetime

from common.errors import AppError
from common.logging_setup import get_logger
from common.milvus_client import VectorRecord, VectorStore
from memory.model import (
    UNCERTAINTY_THRESHOLD,
    Memory,
    MemoryLayer,
    compute_expires_at,
    compute_importance,
    determine_layer,
)

logger = get_logger()

# 降级提示语（EVAL-028）
DEGRADED_RECALL_MESSAGE = "我暂时想不起来了"
UNCERTAIN_PREFIX = "可能不准确："


@dataclass
class RecallResult:
    """检索结果（含不确定标注，EVAL-029）。"""
    memories: list[Memory] = field(default_factory=list)
    is_degraded: bool = False         # 是否降级模式
    is_uncertain: bool = False         # 是否不确定
    message: str = ""                  # 降级/不确定提示


class MemoryStore:
    """五层记忆存储。

    80%确定性：分层规则 + 过期清理 + 降级逻辑
    20%语义：VectorStore向量检索
    """

    COLLECTION = "memories"

    def __init__(
        self,
        vector_store: VectorStore | None = None,
    ) -> None:
        self._vector_store = vector_store
        # 工作记忆单独管理（不进入VectorStore）
        self._working_memories: dict[str, list[Memory]] = {}
        # 所有记忆索引（按user_id）
        self._index: dict[str, list[Memory]] = {}

    def add(
        self,
        user_id: str,
        content: str,
        embedding: list[float] | None = None,
        age_days: int = 0,
        frequency: int = 1,
        layer: MemoryLayer | None = None,
    ) -> Memory:
        """添加记忆，自动计算重要性和分层。"""
        importance = compute_importance(content, age_days, frequency)
        determined_layer = layer or determine_layer(importance, age_days)
        memory = Memory(
            id=f"mem-{len(self._index.get(user_id, [])) + 1}",
            user_id=user_id,
            layer=determined_layer,
            content=content,
            importance=importance,
            embedding=embedding or [],
            created_at=datetime.now(),
            expires_at=compute_expires_at(determined_layer, datetime.now()),
        )

        # 工作记忆单独存储
        if determined_layer == MemoryLayer.WORKING:
            self._working_memories.setdefault(user_id, []).append(memory)
        # 其他层进入VectorStore（如有embedding）和索引
        if embedding and self._vector_store:
            self._vector_store.insert(
                self.COLLECTION,
                VectorRecord(
                    id=memory.id,
                    vector=embedding,
                    metadata={"user_id": user_id, "layer": determined_layer.value},
                    user_id=user_id,
                ),
            )
        self._index.setdefault(user_id, []).append(memory)
        logger.info(
            "memory_added user=%s layer=%s importance=%s",
            user_id, determined_layer.value, importance,
        )
        return memory

    def recall(
        self,
        user_id: str,
        query_embedding: list[float] | None = None,
        top_k: int = 5,
    ) -> RecallResult:
        """检索记忆（含降级和不确定标注）。

        降级（EVAL-028）：VectorStore不可用→仅工作记忆
        不确定（EVAL-029）：top结果相关性<0.6→标注"可能不准确"
        """
        # 降级：VectorStore不可用或无embedding
        if not query_embedding or not self._vector_store:
            working = self._working_memories.get(user_id, [])
            logger.warning("memory_recall_degraded user=%s", user_id)
            return RecallResult(
                memories=list(working),
                is_degraded=True,
                message=DEGRADED_RECALL_MESSAGE,
            )

        try:
            results = self._vector_store.search(
                self.COLLECTION,
                query_embedding,
                top_k=top_k,
                filter_expr=f"user_id={user_id}",
            )
        except Exception:
            logger.exception("memory_recall_failed user=%s", user_id)
            working = self._working_memories.get(user_id, [])
            return RecallResult(
                memories=list(working),
                is_degraded=True,
                message=DEGRADED_RECALL_MESSAGE,
            )

        # 构建Memory列表 + 检查不确定性
        memories: list[Memory] = []
        is_uncertain = False
        for record, score in results:
            user_memories = self._index.get(user_id, [])
            for mem in user_memories:
                if mem.id == record.id:
                    memories.append(mem)
                    break
            # top结果相关性<0.6 → 不确定
            if score < UNCERTAINTY_THRESHOLD:
                is_uncertain = True

        message = UNCERTAIN_PREFIX if is_uncertain else ""
        return RecallResult(
            memories=memories,
            is_uncertain=is_uncertain,
            message=message,
        )

    def request_delete(self, user_id: str, memory_id: str) -> dict[str, object]:
        """请求删除记忆（硬规则#39：AI不直接执行，需人类确认）。

        Returns:
            确认请求信息，包含memory_id和待删除内容预览。
        """
        user_memories = self._index.get(user_id, [])
        target = next((m for m in user_memories if m.id == memory_id), None)
        if target is None:
            raise AppError(
                code="MEMORY_NOT_FOUND",
                message="记忆不存在",
                status_code=404,
            )
        logger.info(
            "memory_delete_requested user=%s memory=%s",
            user_id, memory_id,
        )
        return {
            "memory_id": memory_id,
            "content_preview": target.content[:50],
            "layer": target.layer.value,
            "requires_human_confirmation": True,
            "message": "删除操作需人类确认，AI不直接执行",
        }

    def confirm_delete(self, user_id: str, memory_id: str) -> bool:
        """确认删除（仅人类确认后调用）。"""
        user_memories = self._index.get(user_id, [])
        target = next((m for m in user_memories if m.id == memory_id), None)
        if target is None:
            return False
        user_memories.remove(target)
        # 工作记忆同步删除
        working = self._working_memories.get(user_id, [])
        for m in working:
            if m.id == memory_id:
                working.remove(m)
                break
        # VectorStore删除
        if self._vector_store and target.embedding:
            self._vector_store.delete(self.COLLECTION, memory_id)
        logger.info("memory_deleted user=%s memory=%s", user_id, memory_id)
        return True

    def cleanup_expired(self, user_id: str = "") -> int:
        """清理过期记忆（边界场景：存储空间不足）。"""
        cleaned = 0
        if user_id:
            user_memories = self._index.get(user_id, [])
            expired = [m for m in user_memories if m.is_expired()]
            for m in expired:
                user_memories.remove(m)
                cleaned += 1
        else:
            for _uid, memories in self._index.items():
                expired = [m for m in memories if m.is_expired()]
                for m in expired:
                    memories.remove(m)
                    cleaned += 1
        if cleaned:
            logger.info("memory_cleanup_expired count=%s user=%s", cleaned, user_id)
        return cleaned

    def get_user_memories(self, user_id: str, layer: MemoryLayer | None = None) -> list[Memory]:
        """获取用户记忆（按层过滤，多租户隔离）。"""
        memories = self._index.get(user_id, [])
        if layer:
            return [m for m in memories if m.layer == layer]
        return list(memories)
