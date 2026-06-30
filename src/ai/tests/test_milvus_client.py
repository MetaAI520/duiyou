"""Milvus向量存储测试 — InMemoryVectorStore实现。

覆盖场景：
- 正常：插入/检索/删除
- 边界：空集合/过滤
- 幂等：同ID覆盖（硬规则#45）
- 多租户：filter_expr隔离
"""

import pytest

from common.milvus_client import InMemoryVectorStore, VectorRecord


class TestInMemoryVectorStore:
    """内存向量存储测试。"""

    def test_insert_and_search(self) -> None:
        """WHEN 插入向量并检索, THEN 返回相似度排序结果。"""
        store = InMemoryVectorStore()
        record = VectorRecord(
            id="r1",
            vector=[1.0, 0.0, 0.0],
            metadata={"user_id": "u1"},
            user_id="u1",
        )
        store.insert("test", record)
        results = store.search("test", [1.0, 0.0, 0.0], top_k=1)
        assert len(results) == 1
        assert results[0][0].id == "r1"
        assert results[0][1] == pytest.approx(1.0)  # 余弦相似度=1

    def test_insert_idempotent(self) -> None:
        """WHEN 同ID重复插入, THEN 覆盖旧记录（硬规则#45幂等）。"""
        store = InMemoryVectorStore()
        r1 = VectorRecord(id="r1", vector=[1.0], metadata={}, user_id="u1")
        r2 = VectorRecord(id="r1", vector=[0.5], metadata={}, user_id="u1")
        store.insert("test", r1)
        store.insert("test", r2)
        results = store.search("test", [1.0], top_k=10)
        assert len(results) == 1  # 只有一条（覆盖）

    def test_search_empty_collection(self) -> None:
        """WHEN 检索空集合, THEN 返回空列表。"""
        store = InMemoryVectorStore()
        results = store.search("nonexistent", [1.0], top_k=5)
        assert results == []

    def test_search_with_filter(self) -> None:
        """WHEN 带过滤条件检索, THEN 只返回匹配记录（多租户隔离）。"""
        store = InMemoryVectorStore()
        store.insert("test", VectorRecord(
            id="r1", vector=[1.0], metadata={"user_id": "u1"}, user_id="u1"
        ))
        store.insert("test", VectorRecord(
            id="r2", vector=[1.0], metadata={"user_id": "u2"}, user_id="u2"
        ))
        results = store.search("test", [1.0], top_k=10, filter_expr="user_id=u1")
        assert len(results) == 1
        assert results[0][0].user_id == "u1"

    def test_delete_record(self) -> None:
        """WHEN 删除记录, THEN 不再被检索到。"""
        store = InMemoryVectorStore()
        store.insert("test", VectorRecord(
            id="r1", vector=[1.0], metadata={}, user_id="u1"
        ))
        assert store.delete("test", "r1") is True
        results = store.search("test", [1.0])
        assert results == []

    def test_delete_nonexistent_returns_false(self) -> None:
        """WHEN 删除不存在的记录, THEN 返回False。"""
        store = InMemoryVectorStore()
        assert store.delete("test", "nonexistent") is False

    def test_search_topk_limit(self) -> None:
        """WHEN top_k=2, THEN 最多返回2条。"""
        store = InMemoryVectorStore()
        for i in range(5):
            store.insert("test", VectorRecord(
                id=f"r{i}", vector=[float(i)], metadata={}, user_id="u1"
            ))
        results = store.search("test", [0.0], top_k=2)
        assert len(results) == 2
