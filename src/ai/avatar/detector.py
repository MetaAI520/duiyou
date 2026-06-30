"""AI味检测器 — EVAL-008 评分阈值<0.3。

100%确定性规则匹配（80/20原则）。
检测维度：
1. AI常见措辞（强信号，+0.3/个）
2. 过度结构化（中信号，+0.2/个）
3. 过度正式（弱信号，+0.15/个）
4. 过度礼貌（弱信号，+0.1/个）

总分上限1.0。<0.3=合格（去AI味成功）。
"""

import re

# EVAL-008 no_go 强信号措辞（每个+0.3）
AI_PHRASES_STRONG: tuple[str, ...] = (
    "作为一个AI", "我是AI助手", "我是人工智能",
    "很高兴认识你", "很高兴见到你",
    "根据分析", "根据您的画像", "根据数据",
    "契合度", "匹配度",  # "你们有83%的契合度"
    "请问有什么可以帮助", "有什么可以帮您",
    "非常感谢您的分享", "希望对您有帮助",
    "作为一个助手", "作为AI",
)

# 过度结构化（每个+0.2）
STRUCTURE_PATTERNS: tuple[str, ...] = (
    r"\d+\.\s",              # "1. 2. 3." 列表
    r"首先.{0,20}其次",      # 首先...其次
    r"其次.{0,20}最后",      # 其次...最后
    r"总结一下",
    r"综上所述",
    r"总而言之",
)

# 过度正式（每个+0.15）
OVERLY_FORMAL: tuple[str, ...] = (
    "您好", "敬请", "烦请", "劳驾",
    "请问您", "请问有",
)

# 过度礼貌（每个+0.1）
OVERLY_POLITE: tuple[str, ...] = (
    "谢谢您的分享", "谢谢你的分享",
    "希望能帮助到您", "希望对您有帮助",
    "如果还有问题", "如有需要",
)

# 阈值（EVAL-008）
AI_FLAVOR_THRESHOLD = 0.3
MAX_SCORE = 1.0


def detect_ai_flavor(text: str) -> float:
    """检测文本AI味评分。

    Returns:
        float: 0.0-1.0，<0.3为合格（EVAL-008）
    """
    if not text:
        return 0.0

    score = 0.0

    # 1. AI常见措辞（强信号）
    for phrase in AI_PHRASES_STRONG:
        if phrase in text:
            score += 0.3

    # 2. 过度结构化
    for pattern in STRUCTURE_PATTERNS:
        if re.search(pattern, text):
            score += 0.2

    # 3. 过度正式
    for phrase in OVERLY_FORMAL:
        if phrase in text:
            score += 0.15

    # 4. 过度礼貌
    for phrase in OVERLY_POLITE:
        if phrase in text:
            score += 0.1

    return min(score, MAX_SCORE)


def is_ai_flavor_pass(text: str) -> bool:
    """AI味检测是否通过（<0.3）。"""
    return detect_ai_flavor(text) < AI_FLAVOR_THRESHOLD


def get_ai_flavor_details(text: str) -> dict[str, list[str] | float]:
    """获取AI味检测详情（用于调试+可观测性）。"""
    if not text:
        return {"score": 0.0, "matched_strong": [], "matched_structure": [],
                "matched_formal": [], "matched_polite": []}

    matched_strong = [p for p in AI_PHRASES_STRONG if p in text]
    matched_structure = [p for p in STRUCTURE_PATTERNS if re.search(p, text)]
    matched_formal = [p for p in OVERLY_FORMAL if p in text]
    matched_polite = [p for p in OVERLY_POLITE if p in text]

    return {
        "score": detect_ai_flavor(text),
        "matched_strong": matched_strong,
        "matched_structure": matched_structure,
        "matched_formal": matched_formal,
        "matched_polite": matched_polite,
    }
