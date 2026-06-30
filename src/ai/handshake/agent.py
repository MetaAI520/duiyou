"""握手Agent — 契合度分析+共同话题+画像卡片。

对应需求：REQ-0401/0402/0403
对应评测：EVAL-012（画像卡片）
设计原则：
- 80/20：话题/画像模板化生成，后续可接LLM润色
- 真诚原则：画像公正，禁止"超级可爱/你一定会喜欢"等空洞赞美
- 硬规则#44：握手状态机显式定义
"""

from dataclasses import dataclass, field
from enum import StrEnum

from common.logging_setup import get_logger
from match.model import compute_personality_fit, compute_semantic_score

logger = get_logger()

# 画像卡片约束（AC-13.2 + EVAL-012）
PORTRAIT_MIN_CHARS = 50
PORTRAIT_MAX_CHARS = 100

# 禁止词（EVAL-012 no_go）
FORBIDDEN_PORTRAIT_PHRASES = (
    "超级可爱", "超级有趣", "你一定会喜欢", "非常完美",
    "无可挑剔", "命中注定", "灵魂伴侣",
)

# 通用话题模板（边界场景：兴趣交集<2个）
GENERIC_TOPICS = [
    ("最近上映的电影", "最近有什么好看的电影吗？"),
    ("周末计划", "周末一般喜欢做什么呀？"),
    ("美食探索", "有没有什么好吃的店推荐？"),
]


class HandshakeStatus(StrEnum):
    """握手状态机（硬规则#44）。"""
    PENDING = "pending"
    COMPLETED = "completed"
    FAILED = "failed"


@dataclass
class CommonTopic:
    """共同话题。"""
    title: str
    intro: str = ""           # 一句话引导
    is_generic: bool = False  # 是否通用话题（非兴趣交集）


@dataclass
class HandshakeResult:
    """握手结果。"""
    handshake_id: str
    user_a_id: str
    user_b_id: str
    fit_score: float = 0.0           # 契合度
    common_topics: list[CommonTopic] = field(default_factory=list)
    portrait_a: str = ""             # 用户A的画像（展示给B）
    portrait_b: str = ""             # 用户B的画像（展示给A）
    icebreaker_hint: str = ""        # 破冰话术建议
    status: HandshakeStatus = HandshakeStatus.PENDING
    is_low_confidence: bool = False  # 契合度<60%


class HandshakeAgent:
    """握手Agent。

    80%确定性：契合度计算+话题交集+画像模板
    20%LLM：画像润色（后续接入）
    """

    def __init__(self) -> None:
        self._results: dict[str, HandshakeResult] = {}

    def shake(
        self,
        handshake_id: str,
        user_a_id: str,
        user_b_id: str,
        vector_a: list[float],
        vector_b: list[float],
        interests_a: list[str],
        interests_b: list[str],
        profile_a: dict[str, str],
        profile_b: dict[str, str],
        consent_a: bool = True,
        consent_b: bool = True,
    ) -> HandshakeResult:
        """执行AI握手。

        Args:
            consent_a/consent_b: 是否同意展示画像（REQ-0402）
        """
        # 1. 契合度分析
        semantic = compute_semantic_score(vector_a, vector_b)
        personality = compute_personality_fit(vector_a, vector_b)
        fit_score = round((semantic + personality) / 2, 4)

        # 2. 共同话题生成
        common_topics = self._generate_topics(interests_a, interests_b)

        # 3. 画像卡片生成（需双方同意）
        portrait_a = self._generate_portrait(user_b_id, profile_a) if consent_a else ""
        portrait_b = self._generate_portrait(user_a_id, profile_b) if consent_b else ""

        # 4. 破冰话术
        icebreaker = self._generate_icebreaker(common_topics, fit_score)

        result = HandshakeResult(
            handshake_id=handshake_id,
            user_a_id=user_a_id,
            user_b_id=user_b_id,
            fit_score=fit_score,
            common_topics=common_topics,
            portrait_a=portrait_a,
            portrait_b=portrait_b,
            icebreaker_hint=icebreaker,
            status=HandshakeStatus.COMPLETED,
            is_low_confidence=fit_score < 0.6,
        )
        self._results[handshake_id] = result
        logger.info(
            "handshake_completed id=%s fit=%s topics=%s",
            handshake_id, fit_score, len(common_topics),
        )
        return result

    def _generate_topics(
        self,
        interests_a: list[str],
        interests_b: list[str],
    ) -> list[CommonTopic]:
        """生成共同话题TOP3（REQ-0403）。"""
        # 兴趣交集
        common = set(interests_a) & set(interests_b)
        topics: list[CommonTopic] = []
        for interest in list(common)[:3]:
            topics.append(CommonTopic(
                title=interest,
                intro=f"你们都喜欢{interest}，可以从这个聊起",
            ))
        # 边界：交集<3，补充通用话题
        if len(topics) < 3:
            for title, intro in GENERIC_TOPICS[:3 - len(topics)]:
                topics.append(CommonTopic(title=title, intro=intro, is_generic=True))
        return topics[:3]

    def _generate_portrait(
        self,
        for_user_id: str,
        profile: dict[str, str],
    ) -> str:
        """生成画像卡片（EVAL-012，50-100字，禁止空洞赞美）。"""
        interests = profile.get("interests", "")
        style = profile.get("style", "")
        # 模板化生成（80%确定性）
        parts: list[str] = []
        if style:
            parts.append(style)
        if interests:
            parts.append(f"喜欢{interests}")
        portrait = "，".join(parts) + "。"
        # 长度约束
        if len(portrait) < PORTRAIT_MIN_CHARS:
            portrait += "是个有意思的人，值得聊聊。"
        if len(portrait) > PORTRAIT_MAX_CHARS:
            portrait = portrait[:PORTRAIT_MAX_CHARS]
        return portrait

    def _generate_icebreaker(
        self,
        topics: list[CommonTopic],
        fit_score: float,
    ) -> str:
        """生成破冰话术建议。"""
        if not topics:
            return "你们可以自由发挥，聊聊最近的事"
        if fit_score < 0.6:
            return f"试试看从{topics[0].title}聊起？"
        return f"推荐从{topics[0].title}开始，你们都有兴趣"

    def get_result(self, handshake_id: str) -> HandshakeResult | None:
        """获取握手结果。"""
        return self._results.get(handshake_id)


def validate_portrait(portrait: str) -> bool:
    """验证画像不含禁止词（EVAL-012 no_go）。"""
    return not any(phrase in portrait for phrase in FORBIDDEN_PORTRAIT_PHRASES)
