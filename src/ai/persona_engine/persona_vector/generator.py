"""人格向量生成器 — 从引导对话历史生成128维人格向量。

对应需求：REQ-0102
对应评测：EVAL-004（人格向量生成）

80/20原则：
- 80% 确定性：维度权重计算、归一化、置信度
- 20% LLM/Embedding：从对话历史提取语义特征
"""

from common.embedding_client import EmbeddingClient
from common.llm_client import LLMClient
from common.logging_setup import get_logger
from persona_engine.onboarding.state import OnboardingSession
from persona_engine.persona_vector.model import (
    DIMENSION_RANGES,
    PersonaVector,
    VectorVersion,
)

logger = get_logger()

# 各维度的对话历史提取关键词（确定性托底）
DIMENSION_KEYWORDS: dict[str, list[str]] = {
    "hobby": ["电影", "音乐", "游戏", "运动", "读书", "旅行", "美食", "摄影"],
    "lifestyle": ["早起", "熬夜", "宅", "出门", "工作", "周末", "习惯"],
    "emotion": ["开心", "难过", "压力", "放松", "焦虑", "平静", "激动"],
    "social": ["朋友", "聚会", "独处", "社交", "倾听", "活跃", "安静"],
    "expression": ["表情包", "文字", "长句", "短句", "语音", "表情"],
}


class PersonaVectorGenerator:
    """人格向量生成器。

    使用Embedding提取语义 + 确定性权重计算。
    """

    SCENE = "persona_vector_generation"

    def __init__(
        self,
        embedding_client: EmbeddingClient,
        llm_client: LLMClient | None = None,
    ) -> None:
        self.embedding = embedding_client
        self.llm = llm_client

    def generate(self, session: OnboardingSession) -> PersonaVector:
        """从引导对话会话生成人格向量。

        步骤：
        1. 按维度聚合对话内容
        2. 每个维度生成Embedding向量
        3. 拼接为128维向量
        4. 计算置信度
        """
        pv = PersonaVector(user_id=session.user_id, version=VectorVersion.V1)

        # 步骤1：按维度聚合对话内容
        dim_texts = self._aggregate_by_dimension(session)

        # 步骤2：每个维度生成Embedding
        for dim_name, text in dim_texts.items():
            if not text:
                continue
            try:
                resp = self.embedding.embed(text, scene=self.SCENE)
                # 取前25维（或填充到25维）
                start, end = DIMENSION_RANGES[dim_name]
                expected = end - start
                if len(resp.vector) >= expected:
                    pv.set_dimension(dim_name, resp.vector[:expected])
                else:
                    padded = resp.vector + [0.0] * (expected - len(resp.vector))
                    pv.set_dimension(dim_name, padded)
            except Exception:
                logger.exception("persona_vector_dim_failed dim=%s", dim_name)
                # 降级：使用关键词匹配确定性向量
                fallback = self._keyword_fallback(dim_name, text)
                pv.set_dimension(dim_name, fallback)

        # 步骤3：元数据维度（开放性/外向性/稳定性）
        meta = self._compute_meta_scores(session)
        pv.set_dimension("meta", meta)

        # 步骤4：计算置信度
        pv.confidence = self._compute_confidence(session, dim_texts)

        logger.info(
            "persona_vector_generated user=%s confidence=%.2f",
            session.user_id,
            pv.confidence,
        )
        return pv

    def _aggregate_by_dimension(self, session: OnboardingSession) -> dict[str, str]:
        """按维度聚合对话历史内容。"""
        result: dict[str, list[str]] = {dim: [] for dim in DIMENSION_KEYWORDS}
        for h in session.history:
            content = h.get("content", "")
            for dim, keywords in DIMENSION_KEYWORDS.items():
                if any(kw in content for kw in keywords):
                    result[dim].append(content)
        return {dim: " ".join(texts) for dim, texts in result.items()}

    @staticmethod
    def _keyword_fallback(dim_name: str, text: str) -> list[float]:
        """关键词匹配降级向量（确定性）。"""
        keywords = DIMENSION_KEYWORDS.get(dim_name, [])
        start, end = DIMENSION_RANGES[dim_name]
        expected = end - start
        vector = [0.0] * expected
        for i, kw in enumerate(keywords):
            if i >= expected:
                break
            if kw in text:
                vector[i] = 1.0
        # 归一化
        mag = sum(v * v for v in vector) ** 0.5
        if mag > 0:
            vector = [v / mag for v in vector]
        return vector

    @staticmethod
    def _compute_meta_scores(session: OnboardingSession) -> list[float]:
        """计算元数据维度（开放性/外向性/稳定性）。"""
        # 简化：基于对话轮次和维度采集数
        round_count = max(session.round_count, 1)
        dim_count = len(session.collected_dimensions)
        openness = min(dim_count / 5.0, 1.0)  # 采集维度越多越开放
        extroversion = min(round_count / 10.0, 1.0)  # 对话越多越外向
        stability = 1.0 - min(session.consecutive_skip_count / 5.0, 1.0)
        return [openness, extroversion, stability]

    @staticmethod
    def _compute_confidence(
        session: OnboardingSession, dim_texts: dict[str, str]
    ) -> float:
        """计算向量置信度。

        置信度 = 采集维度覆盖率 × 对话轮次充分率 × (1 - 跳过率)
        """
        dim_coverage = len([t for t in dim_texts.values() if t]) / 5.0
        round_sufficiency = min(session.round_count / 10.0, 1.0)
        skip_penalty = min(session.consecutive_skip_count / 5.0, 0.5)
        confidence = dim_coverage * round_sufficiency * (1.0 - skip_penalty)
        return round(confidence, 2)
