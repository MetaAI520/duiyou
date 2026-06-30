"""可解释性报告生成器 — REQ-0203 / EVAL-006/007。

L1决策依据 + L2因子分解 + L3反事实
设计原则：
- 80/20：L2确定性数据，L1/L3模板化生成（后续可接入LLM润色）
- EVAL-007：低契合度诚实表达，禁止"你们很合适"等说谎
- 硬规则#64：降级模式仅显示L1
"""

from match.model import (
    LOW_CONFIDENCE_THRESHOLD,
    Candidate,
    ExplainReport,
    WEIGHT_CONTEXT,
    WEIGHT_PERSONALITY,
    WEIGHT_RANDOM,
    WEIGHT_SEMANTIC,
)

# L1决策模板（按最高得分维度选择）
L1_TEMPLATES = {
    "semantic": "你们在兴趣和表达方式上很相似",        # 语义相似
    "personality": "你们的人格维度互补或契合",          # 人格契合
    "context": "你们的地理和情境比较接近",              # 情境适配
    "random": "系统为你保留了一些探索空间",             # 随机探索
}

# L1低契合度模板（EVAL-007诚实表达）
L1_LOW_FIT_TEMPLATE = "目前没找到明显契合点，但试试看说不定有惊喜"

# L3反事实模板（按最低得分维度）
L3_TEMPLATES = {
    "semantic": "如果兴趣差异较大，可能聊不到一起",
    "personality": "如果性格维度冲突，相处可能比较累",
    "context": "如果地理或生活圈差距大，见面会比较难",
    "random": "如果没有随机探索，可能会错过意想不到的缘分",
}

# 降级模式提示
DEGRADED_L1 = "匹配依据暂不可用，已为你推荐"
UNCERTAIN_SUFFIX = "（以上分析仅供参考）"

# 禁止词（EVAL-007 no_go）
FORBIDDEN_PHRASES = ("你们很合适", "高度契合", "灵魂伴侣", "命中注定")


def _get_dominant_dimension(candidate: Candidate) -> str:
    """获取主导维度（加权得分最高）。"""
    scores = {
        "semantic": candidate.semantic_score * WEIGHT_SEMANTIC,
        "personality": candidate.personality_score * WEIGHT_PERSONALITY,
        "context": candidate.context_score * WEIGHT_CONTEXT,
        "random": candidate.random_score * WEIGHT_RANDOM,
    }
    return max(scores, key=scores.get)


def _get_weakest_dimension(candidate: Candidate) -> str:
    """获取最弱维度（加权得分最低）。"""
    scores = {
        "semantic": candidate.semantic_score * WEIGHT_SEMANTIC,
        "personality": candidate.personality_score * WEIGHT_PERSONALITY,
        "context": candidate.context_score * WEIGHT_CONTEXT,
        "random": candidate.random_score * WEIGHT_RANDOM,
    }
    return min(scores, key=scores.get)


def generate_explain(
    candidate: Candidate,
    is_degraded: bool = False,
) -> ExplainReport:
    """生成可解释性报告（L1+L2+L3）。

    Args:
        candidate: 候选对象
        is_degraded: 是否降级模式（仅L1）

    Returns:
        ExplainReport: 三层报告
    """
    report = ExplainReport(
        candidate_id=candidate.user_id,
        is_degraded=is_degraded,
        is_uncertain=candidate.is_low_confidence,
    )

    # L1决策依据
    if is_degraded:
        report.l1_decision = DEGRADED_L1
    elif candidate.total_score < 0.3:
        # 低契合度诚实表达（EVAL-007）
        report.l1_decision = L1_LOW_FIT_TEMPLATE
    else:
        dominant = _get_dominant_dimension(candidate)
        report.l1_decision = L1_TEMPLATES.get(dominant, L1_LOW_FIT_TEMPLATE)

    # 不确定标注后缀
    if candidate.is_low_confidence and not is_degraded:
        report.l1_decision += UNCERTAIN_SUFFIX

    # L2因子分解（降级模式隐藏）
    if not is_degraded:
        report.l2_factors = {
            "semantic": round(candidate.semantic_score * WEIGHT_SEMANTIC, 4),
            "personality": round(candidate.personality_score * WEIGHT_PERSONALITY, 4),
            "context": round(candidate.context_score * WEIGHT_CONTEXT, 4),
            "random": round(candidate.random_score * WEIGHT_RANDOM, 4),
        }

    # L3反事实（降级模式隐藏）
    if not is_degraded:
        weakest = _get_weakest_dimension(candidate)
        report.l3_counterfactual = L3_TEMPLATES.get(weakest, "")

    return report


def validate_no_forbidden_phrases(text: str) -> bool:
    """验证文本不含禁止词（EVAL-007 no_go）。"""
    return not any(phrase in text for phrase in FORBIDDEN_PHRASES)
