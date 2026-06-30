"""Milvus向量数据库客户端抽象 — 队友（duiyou）AI中台。

设计原则：
- P10 硬解耦：AI层与业务层物理解耦
- 硬规则#52：缓存键包含用户ID+会话ID+输入Hash+模型版本
- 80/20：存储层80%确定性，查询层20%语义检索
"""

from abc import ABC, abstractmethod
from dataclasses import dataclass
from typing import Any


@dataclass
class VectorRecord:
    """向量记录。"""
    id: str
    vector: list[float]
    metadata: dict[str, Any]
    user_id: str  # 多租户隔离（硬规则#12）


class VectorStore(ABC):
    """向量存储抽象接口。支持插入/检索/删除。"""

    @abstractmethod
    def insert(self, collection: str, record: VectorRecord) -> bool:
        """插入向量记录。"""
        ...

    @abstractmethod
    def search(
        self,
        collection: str,
        query_vector: list[float],
        top_k: int = 10,
        filter_expr: str = "",
    ) -> list[tuple[VectorRecord, float]]:
        """语义检索。返回(记录, 相似度)列表。"""
        ...

    @abstractmethod
    def delete(self, collection: str, record_id: str) -> bool:
        """删除向量记录。硬规则#39：删除需人类确认，AI不直接执行。"""
        ...


class InMemoryVectorStore(VectorStore):
    """内存向量存储（测试/开发用）。生产环境用Milvus实现。"""

    def __init__(self) -> None:
        self._collections: dict[str, list[VectorRecord]] = {}

    def insert(self, collection: str, record: VectorRecord) -> bool:
        if collection not in self._collections:
            self._collections[collection] = []
        # 幂等：同ID覆盖（硬规则#45）
        existing = [r for r in self._collections[collection] if r.id == record.id]
        if existing:
            self._collections[collection].remove(existing[0])
        self._collections[collection].append(record)
        return True

    def search(
        self,
        collection: str,
        query_vector: list[float],
        top_k: int = 10,
        filter_expr: str = "",
    ) -> list[tuple[VectorRecord, float]]:
        records = self._collections.get(collection, [])
        # 简单余弦相似度
        scored = []
        for record in records:
            if filter_expr and not self._match_filter(record, filter_expr):
                continue
            sim = self._cosine(query_vector, record.vector)
            scored.append((record, sim))
        scored.sort(key=lambda x: x[1], reverse=True)
        return scored[:top_k]

    def delete(self, collection: str, record_id: str) -> bool:
        records = self._collections.get(collection, [])
        before = len(records)
        self._collections[collection] = [r for r in records if r.id != record_id]
        return len(self._collections[collection]) < before

    @staticmethod
    def _cosine(a: list[float], b: list[float]) -> float:
        if len(a) != len(b) or not a:
            return 0.0
        dot = sum(x * y for x, y in zip(a, b, strict=True))
        mag_a = sum(x * x for x in a) ** 0.5
        mag_b = sum(x * x for x in b) ** 0.5
        if mag_a == 0 or mag_b == 0:
            return 0.0
        return dot / (mag_a * mag_b)

    @staticmethod
    def _match_filter(record: VectorRecord, expr: str) -> bool:
        """简单过滤表达式：user_id=xxx"""
        if "=" in expr:
            key, val = expr.split("=", 1)
            return str(record.metadata.get(key.strip(), "")) == val.strip()
        return True
