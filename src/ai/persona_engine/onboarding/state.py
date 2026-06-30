"""引导对话状态机 — 硬规则#44 显式定义合法转换路径。

状态转换图（AI只能建议，确定性引擎执行）：

    INIT ──start──→ CHATTING ──10轮+5维度──→ COMPLETED
                       │
                       ├──3次"不知道"──→ LIGHTWEIGHT ──3维度──→ COMPLETED
                       │
                       └──user_skip──→ COMPLETED(手动标签)

非法转换由确定性引擎拦截（如 INIT→COMPLETED 跳过对话）。
"""

from dataclasses import dataclass, field
from enum import StrEnum


class OnboardingState(StrEnum):
    """引导对话状态。"""
    INIT = "init"
    CHATTING = "chatting"
    LIGHTWEIGHT = "lightweight"  # 轻量模式（3次"不知道"触发）
    COMPLETED = "completed"


# 合法转换路径（硬规则#44：显式定义）
VALID_TRANSITIONS: dict[OnboardingState, set[OnboardingState]] = {
    OnboardingState.INIT: {OnboardingState.CHATTING},
    OnboardingState.CHATTING: {OnboardingState.LIGHTWEIGHT, OnboardingState.COMPLETED},
    OnboardingState.LIGHTWEIGHT: {OnboardingState.COMPLETED},
    OnboardingState.COMPLETED: set(),  # 终态
}

# 5个兴趣维度（REQ-0101：覆盖≥5个兴趣维度）
INTEREST_DIMENSIONS = (
    "hobby",        # 兴趣爱好
    "lifestyle",    # 生活方式
    "emotion",      # 情绪基线
    "social",       # 社交偏好
    "expression",   # 表达习惯
)

# 轻量模式仅采集3个核心维度
LIGHTWEIGHT_DIMENSIONS = ("hobby", "lifestyle", "emotion")

# 阈值（REQ-0101）
MIN_ROUNDS_FULL = 10       # 完整模式最少10轮
MIN_ROUNDS_LIGHT = 3       # 轻量模式最少3轮
SKIP_KEYWORDS = {"不知道", "随便", "都行", "无所谓", "不清楚"}
SKIP_THRESHOLD = 3         # 连续3次"不知道"触发轻量模式


@dataclass
class OnboardingSession:
    """引导对话会话状态。

    不可变约束：状态变更必须通过 transition_to()，禁止直接赋值。
    """
    session_id: str
    user_id: str
    state: OnboardingState = OnboardingState.INIT
    round_count: int = 0
    collected_dimensions: set[str] = field(default_factory=set)
    consecutive_skip_count: int = 0
    history: list[dict[str, str]] = field(default_factory=list)

    def transition_to(self, new_state: OnboardingState) -> None:
        """状态转换。非法转换抛ValueError（硬规则#44）。"""
        if new_state not in VALID_TRANSITIONS.get(self.state, set()):
            msg = f"非法状态转换: {self.state}→{new_state}"
            raise ValueError(msg)
        self.state = new_state

    def add_round(self, user_msg: str, ai_msg: str, dimension: str | None = None) -> None:
        """追加一轮对话。追踪轮次与维度采集。"""
        self.round_count += 1
        self.history.append({"role": "user", "content": user_msg})
        self.history.append({"role": "assistant", "content": ai_msg})

        if dimension and dimension in INTEREST_DIMENSIONS:
            self.collected_dimensions.add(dimension)

        # 跳过关键词检测
        if any(kw in user_msg for kw in SKIP_KEYWORDS):
            self.consecutive_skip_count += 1
        else:
            self.consecutive_skip_count = 0

    def is_skip_threshold_reached(self) -> bool:
        """是否达到轻量模式触发阈值。"""
        return self.consecutive_skip_count >= SKIP_THRESHOLD

    def is_complete(self) -> bool:
        """是否满足完成条件。"""
        if self.state == OnboardingState.LIGHTWEIGHT:
            return (
                self.round_count >= MIN_ROUNDS_LIGHT
                and len(self.collected_dimensions) >= 3
            )
        return (
            self.state == OnboardingState.CHATTING
            and self.round_count >= MIN_ROUNDS_FULL
            and len(self.collected_dimensions) >= 5
        )

    def target_dimensions(self) -> tuple[str, ...]:
        """当前状态应采集的维度。"""
        if self.state == OnboardingState.LIGHTWEIGHT:
            return LIGHTWEIGHT_DIMENSIONS
        return INTEREST_DIMENSIONS
