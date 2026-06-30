"""人格向量测试 — 对应 EVAL-004 + REQ-0102。

覆盖场景：
- 正常：从对话历史生成128维向量
- 边界：空对话/跳过对话→低置信度
- 异常：Embedding失败→关键词降级
- 校验：维度范围/归一化/版本管理
"""

import pytest

from common.embedding_client import EmbeddingClient, EmbeddingResponse, MockEmbeddingClient
from persona_engine.onboarding.state import OnboardingSession, OnboardingState
from persona_engine.persona_vector.generator import (
    DIMENSION_KEYWORDS,
    PersonaVectorGenerator,
)
from persona_engine.persona_vector.model import (
    DIMENSION_RANGES,
    VECTOR_DIMENSION,
    PersonaVector,
)


class TestPersonaVectorModel:
    """人格向量模型测试。"""

    def test_default_vector_is_128_dim(self) -> None:
        """WHEN 创建默认向量, THEN 为128维全零。"""
        pv = PersonaVector(user_id="u1")
        assert len(pv.vector) == VECTOR_DIMENSION == 128
        assert pv.is_valid() is False  # 全零无效

    def test_set_dimension_validates_range(self) -> None:
        """WHEN 设置维度值数量不符, THEN 抛ValueError。"""
        pv = PersonaVector(user_id="u1")
        with pytest.raises(ValueError, match="需要25"):
            pv.set_dimension("hobby", [0.1] * 10)  # 应该25个

    def test_set_dimension_unknown_raises(self) -> None:
        """WHEN 设置未知维度, THEN 抛ValueError。"""
        pv = PersonaVector(user_id="u1")
        with pytest.raises(ValueError, match="未知维度"):
            pv.set_dimension("unknown", [0.1] * 25)

    def test_set_and_get_dimension(self) -> None:
        """WHEN 设置hobby维度, THEN get_dimension返回相同值。"""
        pv = PersonaVector(user_id="u1")
        values = [0.5] * 25
        pv.set_dimension("hobby", values)
        assert pv.get_dimension("hobby") == values

    def test_is_valid_after_setting(self) -> None:
        """WHEN 设置非零维度, THEN is_valid返回True。"""
        pv = PersonaVector(user_id="u1")
        pv.set_dimension("hobby", [1.0] * 25)
        assert pv.is_valid() is True

    def test_wrong_dimension_raises(self) -> None:
        """WHEN 传入错误维度向量, THEN 抛ValueError。"""
        with pytest.raises(ValueError, match="维度必须为128"):
            PersonaVector(user_id="u1", vector=[0.0] * 100)

    def test_to_storage_dict(self) -> None:
        """WHEN 序列化, THEN 包含所有字段。"""
        pv = PersonaVector(user_id="u1", confidence=0.8)
        d = pv.to_storage_dict()
        assert d["user_id"] == "u1"
        assert d["dimension"] == 128
        assert d["confidence"] == 0.8
        assert d["version"] == "v1"


class TestPersonaVectorGenerator:
    """人格向量生成器测试（EVAL-004）。"""

    def _build_session_with_history(self) -> OnboardingSession:
        """构建有对话历史的会话。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.add_round("我喜欢看电影和听音乐", "诺兰的？", dimension="hobby")
        session.add_round("周末喜欢宅家", "宅家也不错", dimension="lifestyle")
        session.add_round("最近压力大，靠运动放松", "运动好习惯", dimension="emotion")
        session.add_round("和朋友聚会时我比较活跃", "社牛呀", dimension="social")
        session.add_round("我聊天喜欢用表情包", "哈哈", dimension="expression")
        return session

    def test_generate_returns_128_dim_vector(self) -> None:
        """WHEN 从对话历史生成, THEN 返回128维向量（EVAL-004）。"""
        gen = PersonaVectorGenerator(MockEmbeddingClient(dimension=128))
        session = self._build_session_with_history()
        pv = gen.generate(session)
        assert len(pv.vector) == 128
        assert pv.is_valid() is True

    def test_generate_includes_all_dimensions(self) -> None:
        """WHEN 生成向量, THEN 5个维度+元数据都有值。"""
        gen = PersonaVectorGenerator(MockEmbeddingClient(dimension=128))
        session = self._build_session_with_history()
        pv = gen.generate(session)
        for dim_name in DIMENSION_RANGES:
            values = pv.get_dimension(dim_name)
            assert any(v != 0.0 for v in values), f"维度{dim_name}全零"

    def test_generate_confidence_in_range(self) -> None:
        """WHEN 生成向量, THEN 置信度在0-1之间。"""
        gen = PersonaVectorGenerator(MockEmbeddingClient(dimension=128))
        session = self._build_session_with_history()
        pv = gen.generate(session)
        assert 0.0 <= pv.confidence <= 1.0

    def test_generate_empty_session_low_confidence(self) -> None:
        """WHEN 空对话历史, THEN 置信度低。"""
        gen = PersonaVectorGenerator(MockEmbeddingClient(dimension=128))
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        pv = gen.generate(session)
        assert pv.confidence < 0.3  # 空对话置信度低

    def test_embedding_failure_falls_back_to_keywords(self) -> None:
        """WHEN Embedding失败, THEN 降级到关键词匹配（REQ-0102降级）。"""

        class FailingEmbedding(EmbeddingClient):
            def embed(self, text: str, scene: str = "persona") -> EmbeddingResponse:
                raise RuntimeError("Embedding服务不可用")

        gen = PersonaVectorGenerator(FailingEmbedding())
        session = self._build_session_with_history()
        pv = gen.generate(session)
        # 降级后仍应生成有效向量
        assert len(pv.vector) == 128
        # 关键词命中的维度应有值
        hobby_values = pv.get_dimension("hobby")
        assert any(v != 0.0 for v in hobby_values)

    def test_skip_session_reduces_confidence(self) -> None:
        """WHEN 用户多次跳过, THEN 置信度降低。"""
        gen = PersonaVectorGenerator(MockEmbeddingClient(dimension=128))
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        for _ in range(5):
            session.add_round("不知道", "ok")
        pv = gen.generate(session)
        # 跳过5次，置信度应较低
        assert pv.confidence <= 0.5


class TestDimensionKeywords:
    """维度关键词配置测试。"""

    def test_all_dimensions_have_keywords(self) -> None:
        """WHEN 检查配置, THEN 5个维度都有关键词。"""
        assert len(DIMENSION_KEYWORDS) == 5
        for dim, keywords in DIMENSION_KEYWORDS.items():
            assert len(keywords) > 0, f"维度{dim}无关键词"
