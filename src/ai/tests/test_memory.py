"""五层记忆系统测试 — 对应 EVAL-026~030。

覆盖 REQ-0104 AI行为规格5场景：
- EVAL-026 正常：重要事件→episodic
- EVAL-027 边界：日常闲聊→short_term
- EVAL-028 异常：检索失败→降级到工作记忆
- EVAL-029 不确定：相关性<60%→标注"可能不准确"
- EVAL-030 删除：需人类确认，AI不直接执行
"""

from datetime import datetime, timedelta

import pytest

from common.errors import AppError
from common.milvus_client import InMemoryVectorStore, VectorRecord
from memory.model import (
    EPISODIC_THRESHOLD,
    MemoryLayer,
    compute_expires_at,
    compute_importance,
    determine_layer,
)
from memory.store import (
    DEGRADED_RECALL_MESSAGE,
    UNCERTAIN_PREFIX,
    MemoryStore,
)


class TestImportanceScoring:
    """重要性评分测试（EVAL-026/027）。"""

    def test_emotional_content_high_score(self) -> None:
        """WHEN 含情感关键词, THEN 重要性>0.5。"""
        score = compute_importance("今天升职了非常开心", age_days=0)
        assert score > 0.5

    def test_neutral_content_lower_score(self) -> None:
        """WHEN 日常闲聊, THEN 重要性<0.5（EVAL-027）。"""
        score = compute_importance("今天天气不错", age_days=1, frequency=1)
        assert score < 0.5

    def test_recent_content_higher_than_old(self) -> None:
        """WHEN 年龄越大, THEN 重要性越低（时间衰减）。"""
        recent = compute_importance("普通内容", age_days=0)
        old = compute_importance("普通内容", age_days=20)
        assert recent > old

    def test_high_frequency_boosts_score(self) -> None:
        """WHEN 频率越高, THEN 重要性越高。"""
        low_freq = compute_importance("话题", frequency=1)
        high_freq = compute_importance("话题", frequency=10)
        assert high_freq > low_freq

    def test_score_capped_at_1(self) -> None:
        """WHEN 多因素叠加, THEN 不超过1.0。"""
        score = compute_importance("升职加薪结婚生日", age_days=0, frequency=100)
        assert score <= 1.0


class TestLayering:
    """分层逻辑测试（EVAL-026/027，硬规则#44）。"""

    def test_high_importance_goes_episodic(self) -> None:
        """WHEN importance>0.8, THEN episodic（EVAL-026）。"""
        layer = determine_layer(importance=0.9, age_days=0)
        assert layer == MemoryLayer.EPISODIC

    def test_old_memory_goes_long_term(self) -> None:
        """WHEN age>7天且importance<=0.8, THEN long_term。"""
        layer = determine_layer(importance=0.5, age_days=10)
        assert layer == MemoryLayer.LONG_TERM

    def test_recent_low_importance_goes_short_term(self) -> None:
        """WHEN age<=7且importance<=0.8, THEN short_term（EVAL-027）。"""
        layer = determine_layer(importance=0.2, age_days=1)
        assert layer == MemoryLayer.SHORT_TERM

    def test_episodic_overrides_age(self) -> None:
        """WHEN importance>0.8且age>7, THEN 仍为episodic（优先级最高）。"""
        layer = determine_layer(importance=0.9, age_days=30)
        assert layer == MemoryLayer.EPISODIC


class TestExpiry:
    """过期计算测试。"""

    def test_working_expires_in_24h(self) -> None:
        """WHEN 工作记忆, THEN 24小时后过期。"""
        now = datetime.now()
        expires = compute_expires_at(MemoryLayer.WORKING, now)
        assert expires is not None
        assert expires - now == timedelta(hours=24)

    def test_short_term_expires_in_30_days(self) -> None:
        """WHEN 短期记忆, THEN 30天后过期。"""
        now = datetime.now()
        expires = compute_expires_at(MemoryLayer.SHORT_TERM, now)
        assert expires is not None
        assert expires - now == timedelta(days=30)

    def test_episodic_never_expires(self) -> None:
        """WHEN 情景记忆, THEN 不过期。"""
        expires = compute_expires_at(MemoryLayer.EPISODIC, datetime.now())
        assert expires is None

    def test_semantic_never_expires(self) -> None:
        """WHEN 语义记忆, THEN 不过期。"""
        expires = compute_expires_at(MemoryLayer.SEMANTIC, datetime.now())
        assert expires is None


class TestMemoryStoreAdd:
    """记忆存储-添加测试。"""

    def test_add_auto_layers_emotional_content(self) -> None:
        """WHEN 添加情感内容, THEN 自动分层到episodic。"""
        store = MemoryStore()
        mem = store.add("u1", "今天升职了非常开心", age_days=0)
        assert mem.layer == MemoryLayer.EPISODIC
        assert mem.importance > EPISODIC_THRESHOLD

    def test_add_auto_layers_neutral_content(self) -> None:
        """WHEN 添加日常内容, THEN 自动分层到short_term。"""
        store = MemoryStore()
        mem = store.add("u1", "今天天气不错", age_days=1)
        assert mem.layer == MemoryLayer.SHORT_TERM

    def test_add_with_explicit_layer(self) -> None:
        """WHEN 显式指定layer, THEN 使用指定层。"""
        store = MemoryStore()
        mem = store.add("u1", "会话上下文", layer=MemoryLayer.WORKING)
        assert mem.layer == MemoryLayer.WORKING

    def test_add_stores_in_index(self) -> None:
        """WHEN 添加记忆, THEN 进入用户索引。"""
        store = MemoryStore()
        store.add("u1", "内容1")
        store.add("u1", "内容2")
        assert len(store.get_user_memories("u1")) == 2


class TestMemoryStoreRecall:
    """记忆检索测试（EVAL-028降级/EVAL-029不确定）。"""

    def test_recall_degraded_without_vector_store(self) -> None:
        """WHEN 无VectorStore, THEN 降级到工作记忆（EVAL-028）。"""
        store = MemoryStore()
        store.add("u1", "工作记忆内容", layer=MemoryLayer.WORKING)
        result = store.recall("u1")
        assert result.is_degraded is True
        assert DEGRADED_RECALL_MESSAGE in result.message
        assert len(result.memories) == 1

    def test_recall_degraded_without_embedding(self) -> None:
        """WHEN 无query_embedding, THEN 降级。"""
        store = MemoryStore(vector_store=InMemoryVectorStore())
        result = store.recall("u1")
        assert result.is_degraded is True

    def test_recall_normal_with_vector_store(self) -> None:
        """WHEN 有VectorStore+embedding, THEN 正常检索。"""
        vs = InMemoryVectorStore()
        store = MemoryStore(vector_store=vs)
        # 添加带embedding的记忆
        store.add("u1", "露营话题", embedding=[0.1, 0.2, 0.3])
        # 用相同embedding检索
        result = store.recall("u1", query_embedding=[0.1, 0.2, 0.3])
        assert result.is_degraded is False
        assert len(result.memories) >= 1

    def test_recall_marks_uncertain_when_low_similarity(self) -> None:
        """WHEN 相关性<0.6, THEN 标注'可能不准确'（EVAL-029）。"""
        vs = InMemoryVectorStore()
        store = MemoryStore(vector_store=vs)
        store.add("u1", "音乐话题", embedding=[1.0, 0.0, 0.0])
        # 用不相关embedding检索
        result = store.recall("u1", query_embedding=[0.0, 0.0, 1.0])
        # 相似度低应触发不确定标注
        if result.memories:
            assert result.is_uncertain is True
            assert UNCERTAIN_PREFIX in result.message

    def test_recall_vector_store_failure_degrades(self) -> None:
        """WHEN VectorStore异常, THEN 降级到工作记忆。"""

        class FailingVectorStore(InMemoryVectorStore):
            def search(self, *args: object, **kwargs: object) -> list[tuple[VectorRecord, float]]:
                raise RuntimeError("Milvus不可用")

        store = MemoryStore(vector_store=FailingVectorStore())
        store.add("u1", "工作内容", layer=MemoryLayer.WORKING)
        result = store.recall("u1", query_embedding=[0.1, 0.2])
        assert result.is_degraded is True


class TestMemoryStoreDelete:
    """记忆删除测试（EVAL-030，硬规则#39）。"""

    def test_request_delete_returns_confirmation_info(self) -> None:
        """WHEN 请求删除, THEN 返回确认信息（不直接删除）。"""
        store = MemoryStore()
        mem = store.add("u1", "待删除内容")
        result = store.request_delete("u1", mem.id)
        assert result["requires_human_confirmation"] is True
        assert "AI不直接执行" in result["message"]
        # 记忆仍在
        assert len(store.get_user_memories("u1")) == 1

    def test_request_delete_nonexistent_raises(self) -> None:
        """WHEN 删除不存在记忆, THEN 抛404。"""
        store = MemoryStore()
        with pytest.raises(AppError) as exc:
            store.request_delete("u1", "nonexistent")
        assert exc.value.status_code == 404

    def test_confirm_delete_removes_memory(self) -> None:
        """WHEN 确认删除, THEN 记忆被移除。"""
        store = MemoryStore()
        mem = store.add("u1", "待删除")
        assert store.confirm_delete("u1", mem.id) is True
        assert len(store.get_user_memories("u1")) == 0

    def test_confirm_delete_nonexistent_returns_false(self) -> None:
        """WHEN 确认删除不存在记忆, THEN 返回False。"""
        store = MemoryStore()
        assert store.confirm_delete("u1", "nonexistent") is False


class TestCleanupExpired:
    """过期清理测试。"""

    def test_cleanup_removes_expired_memories(self) -> None:
        """WHEN 清理过期, THEN 过期记忆被移除。"""
        store = MemoryStore()
        mem = store.add("u1", "过期内容", layer=MemoryLayer.WORKING)
        # 手动设置已过期
        mem.expires_at = datetime.now() - timedelta(hours=1)
        cleaned = store.cleanup_expired("u1")
        assert cleaned == 1
        assert len(store.get_user_memories("u1")) == 0

    def test_cleanup_keeps_non_expired(self) -> None:
        """WHEN 清理, THEN 未过期记忆保留。"""
        store = MemoryStore()
        store.add("u1", "未过期", layer=MemoryLayer.EPISODIC)  # episodic不过期
        cleaned = store.cleanup_expired("u1")
        assert cleaned == 0


class TestMultiTenantIsolation:
    """多租户隔离测试（硬规则#12）。"""

    def test_user_a_cannot_see_user_b_memories(self) -> None:
        """WHEN 多用户, THEN user_A看不到user_B记忆。"""
        store = MemoryStore()
        store.add("userA", "A的记忆")
        store.add("userB", "B的记忆")
        a_memories = store.get_user_memories("userA")
        b_memories = store.get_user_memories("userB")
        assert all(m.user_id == "userA" for m in a_memories)
        assert all(m.user_id == "userB" for m in b_memories)
        assert len(a_memories) == 1
        assert len(b_memories) == 1

    def test_recall_isolated_by_user(self) -> None:
        """WHEN 检索, THEN 仅返回当前用户记忆。"""
        vs = InMemoryVectorStore()
        store = MemoryStore(vector_store=vs)
        store.add("userA", "露营", embedding=[1.0, 0.0])
        store.add("userB", "露营", embedding=[1.0, 0.0])
        result_a = store.recall("userA", query_embedding=[1.0, 0.0])
        for mem in result_a.memories:
            assert mem.user_id == "userA"
