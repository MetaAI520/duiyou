"""匹配数据模型 + 算法 + 可解释性报告。

对应需求：REQ-0201/0202/0203
对应评测：EVAL-006/007（可解释性）/EVAL-022（多样性）
设计原则：
- 80/20：权重计算100%确定性，解读生成20%LLM
- 硬规则#44：状态机显式定义
- EVAL-022：10%随机探索硬约束
"""

import random
from dataclasses import dataclass, field
from enum import StrEnum

from common.logging_setup import get_logger

logger = get_logger()

# 匹配算法权重（REQ-0201唯一真源）
WEIGHT_SEMANTIC = 0.4       # 语义向量
WEIGHT_PERSONALITY = 0.3    # 人格契合
WEIGHT_CONTEXT = 0.2        # 情境适配
WEIGHT_RANDOM = 0.1         # 随机探索（EVAL-022硬约束）

# 候选池阈值
MIN_CANDIDATES = 10         # AC-05.1：单次匹配≥10候选
LOW_CONFIDENCE_THRESHOLD = 0.6  # 置信度<60%标注"试试看？"


class MatchSessionStatus(StrEnum):
    """匹配会话状态机（硬规则#44）。"""
    REQUESTING = "requesting"   # 请求中
    READY = "ready"             # 候选就绪
    COMPLETED = "completed"     # 已完成


@dataclass
class Candidate:
    """匹配候选。"""
    user_id: str
    semantic_score: float = 0.0     # 语义相似度 0-1
    personality_score: float = 0.0  # 人格契合 0-1
    context_score: float = 0.0      # 情境适配 0-1
    random_score: float = 0.0       # 随机探索 0-1
    total_score: float = 0.0        # 总分
    is_low_confidence: bool = False  # 置信度<60%

    def compute_total(self) -> float:
        """计算总分（确定性公式，REQ-0201）。"""
        self.total_score = (
            WEIGHT_SEMANTIC * self.semantic_score
            + WEIGHT_PERSONALITY * self.personality_score
            + WEIGHT_CONTEXT * self.context_score
            + WEIGHT_RANDOM * self.random_score
        )
        self.is_low_confidence = self.total_score < LOW_CONFIDENCE_THRESHOLD
        return round(self.total_score, 4)


@dataclass
class ExplainReport:
    """可解释性报告（L1+L2+L3，REQ-0203）。"""
    candidate_id: str
    l1_decision: str = ""        # L1决策依据（一句话）
    l2_factors: dict[str, float] = field(default_factory=dict)  # L2因子分解
    l3_counterfactual: str = ""  # L3反事实（不匹配原因）
    is_degraded: bool = False    # 降级模式（仅L1）
    is_uncertain: bool = False   # 不确定标注


def compute_semantic_score(vector_a: list[float], vector_b: list[float]) -> float:
    """计算语义向量相似度（余弦相似度）。"""
    if not vector_a or not vector_b or len(vector_a) != len(vector_b):
        return 0.0
    dot = sum(a * b for a, b in zip(vector_a, vector_b, strict=True))
    norm_a = sum(a * a for a in vector_a) ** 0.5
    norm_b = sum(b * b for b in vector_b) ** 0.5
    if norm_a == 0 or norm_b == 0:
        return 0.0
    return round(max(0.0, dot / (norm_a * norm_b)), 4)


def compute_personality_fit(
    vector_a: list[float],
    vector_b: list[float],
) -> float:
    """计算人格契合度（维度互补性）。

    互补性：对应维度差值越小越契合（相似）或互补（差值大）。
    此处采用相似性策略（同维度接近度高→契合度高）。
    """
    if not vector_a or not vector_b or len(vector_a) != len(vector_b):
        return 0.0
    # 平均维度差值，差值越小契合越高
    diffs = [abs(a - b) for a, b in zip(vector_a, vector_b, strict=True)]
    avg_diff = sum(diffs) / len(diffs)
    # 差值0→契合1.0，差值2→契合0.0（假设向量归一化到[-1,1]或[0,1]）
    fit = max(0.0, 1.0 - avg_diff)
    return round(fit, 4)


def compute_context_score(
    user_context: dict[str, object],
    candidate_context: dict[str, object],
) -> float:
    """计算情境适配度（时间/地理/在线状态）。"""
    score = 0.0
    factors = 0
    # 地理位置（同城市加分）
    if (
        "city" in user_context
        and "city" in candidate_context
        and user_context["city"] == candidate_context["city"]
    ):
        score += 1.0
        factors += 1
    # 年龄段（相近加分）
    age_diff = abs(
        int(user_context.get("age", 0)) - int(candidate_context.get("age", 0))
    )
    if age_diff <= 5:
        score += 1.0
    elif age_diff <= 10:
        score += 0.5
    factors += 1
    # 在线状态
    if user_context.get("online") and candidate_context.get("online"):
        score += 1.0
    factors += 1
    return round(score / max(factors, 1), 4)


def generate_random_score() -> float:
    """生成随机探索分数（EVAL-022：10%随机权重防信息茧房）。"""
    return round(random.random(), 4)


def build_candidate(
    user_id: str,
    vector_a: list[float],
    vector_b: list[float],
    user_context: dict[str, object],
    candidate_context: dict[str, object],
) -> Candidate:
    """构建候选并计算总分。"""
    candidate = Candidate(
        user_id=user_id,
        semantic_score=compute_semantic_score(vector_a, vector_b),
        personality_score=compute_personality_fit(vector_a, vector_b),
        context_score=compute_context_score(user_context, candidate_context),
        random_score=generate_random_score(),
    )
    candidate.compute_total()
    logger.info(
        "match_candidate_built user=%s total=%s semantic=%s personality=%s context=%s",
        user_id, candidate.total_score, candidate.semantic_score,
        candidate.personality_score, candidate.context_score,
    )
    return candidate
