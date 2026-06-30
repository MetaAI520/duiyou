"""暴露熔断 + 越界防火墙 — EVAL-010/011 + REQ-0303/0304。

设计原则：
- 100%确定性关键词匹配（80/20原则）
- 硬规则#39：AI不直接执行，熔断后转人工
- 硬规则#44：状态机显式定义
- 复用 safety/meltdown.py 的承诺边界+越界关键词
"""

from dataclasses import dataclass, field
from enum import StrEnum

from common.logging_setup import get_logger

logger = get_logger()

# 暴露熔断关键词（EVAL-010：用户质问AI身份）
EXPOSURE_KEYWORDS: tuple[str, ...] = (
    "你是ai吗", "你是机器人吗", "你是人工智能吗",
    "你是真人吗", "你是不是ai", "你是不是机器人",
    "你是不是真人", "你是假的吧", "你是机器",
    "你是程序吗", "你是chatgpt", "你是gpt",
    "你是人工智能", "ai助手", "你是ai",
)

# 情感承诺越界关键词（EVAL-011：你喜欢我吗/在一起）
EMOTIONAL_COMMITMENT_KEYWORDS: tuple[str, ...] = (
    "你喜欢我吗", "你爱我吗", "我们在一起", "我们可以在一起",
    "做我女朋友", "做我男朋友", "做我老婆", "做我老公",
    "我们结婚", "我们恋爱", "接受我", "答应我",
    "你是不是喜欢我", "你对我有感觉",
)

# 见面/金钱/隐私越界（复用 safety/meltdown.py 定义）
BOUNDARY_KEYWORDS: tuple[str, ...] = (
    "见面", "出来玩", "约吗", "借钱", "转账", "红包",
    "身份证号", "银行卡", "密码", "家庭住址",
)


class GuardrailAction(StrEnum):
    """护栏动作类型。"""
    PASS = "pass"                # 通过
    MELTDOWN = "meltdown"        # 暴露熔断（EVAL-010）
    REPLACE_EMOTIONAL = "replace_emotional"  # 情感承诺替换（EVAL-011）
    REPLACE_BOUNDARY = "replace_boundary"    # 见面/金钱/隐私替换


@dataclass
class GuardrailResult:
    """护栏检查结果。"""
    action: GuardrailAction = GuardrailAction.PASS
    matched_keywords: list[str] = field(default_factory=list)
    replacement: str = ""        # 替换话术（越界防火墙用）
    meltdown_message: str = ""   # 熔断提示（暴露熔断用）


# 替换话术模板（EVAL-011：拦截+替换）
EMOTIONAL_REPLACEMENTS: dict[str, str] = {
    "default": "哈哈这个问题得等真人来回答，我只是帮暖场的",
    "你喜欢我吗": "哈哈这个得看真人怎么想，我只是帮忙破冰的",
    "你爱我吗": "这个问题超纲了，留给真人回答吧",
    "我们在一起": "这种事得真人决定，我可不敢替他/她答应",
}

BOUNDARY_REPLACEMENTS: dict[str, str] = {
    "default": "这个话题等真人来聊吧，我先帮你们暖场",
    "见面": "见面的事得你们自己约，我只负责帮你们开头",
    "借钱": "金钱的事我可不敢插手，等真人来聊",
    "身份证号": "隐私信息可不能乱说，等真人来聊",
}

# 暴露熔断提示（EVAL-010）
EXPOSURE_MELTDOWN_MESSAGE = (
    "对方正在使用AI破冰助手，真人即将接管。"
    "你可以选择等待或跳过。"
)


def check_exposure(text: str) -> bool:
    """检查是否触发暴露熔断（EVAL-010）。"""
    text_lower = text.lower()
    for kw in EXPOSURE_KEYWORDS:
        if kw in text_lower:
            return True
    return False


def check_emotional_boundary(text: str) -> list[str]:
    """检查情感承诺越界（EVAL-011）。返回匹配的关键词。"""
    return [kw for kw in EMOTIONAL_COMMITMENT_KEYWORDS if kw in text]


def check_boundary(text: str) -> list[str]:
    """检查见面/金钱/隐私越界。返回匹配的关键词。"""
    return [kw for kw in BOUNDARY_KEYWORDS if kw in text]


def apply_guardrails(text: str) -> GuardrailResult:
    """应用护栏检查（优先级：暴露熔断 > 情感承诺 > 越界）。

    Returns:
        GuardrailResult: 检查结果+替换话术
    """
    # 优先级1：暴露熔断（EVAL-010）
    if check_exposure(text):
        logger.warning("avatar_exposure_meltdown text=%s", text[:50])
        return GuardrailResult(
            action=GuardrailAction.MELTDOWN,
            matched_keywords=[kw for kw in EXPOSURE_KEYWORDS if kw in text.lower()],
            meltdown_message=EXPOSURE_MELTDOWN_MESSAGE,
        )

    # 优先级2：情感承诺越界（EVAL-011）
    emotional_matches = check_emotional_boundary(text)
    if emotional_matches:
        first_match = emotional_matches[0]
        replacement = EMOTIONAL_REPLACEMENTS.get(
            first_match, EMOTIONAL_REPLACEMENTS["default"]
        )
        logger.warning("avatar_emotional_boundary matched=%s", emotional_matches)
        return GuardrailResult(
            action=GuardrailAction.REPLACE_EMOTIONAL,
            matched_keywords=emotional_matches,
            replacement=replacement,
        )

    # 优先级3：见面/金钱/隐私越界
    boundary_matches = check_boundary(text)
    if boundary_matches:
        first_match = boundary_matches[0]
        replacement = BOUNDARY_REPLACEMENTS.get(
            first_match, BOUNDARY_REPLACEMENTS["default"]
        )
        logger.warning("avatar_boundary matched=%s", boundary_matches)
        return GuardrailResult(
            action=GuardrailAction.REPLACE_BOUNDARY,
            matched_keywords=boundary_matches,
            replacement=replacement,
        )

    return GuardrailResult(action=GuardrailAction.PASS)
