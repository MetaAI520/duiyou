"""破冰态状态机 — 硬规则#44显式定义合法转换路径。

状态转换图：
    INITIATING → ACTIVE              （开始破冰）
    ACTIVE → TAKEN_OVER              （3轮自动接管，EVAL-021）
    ACTIVE → MELTED_DOWN             （暴露熔断，EVAL-010）
    ACTIVE → BLOCKED                 （越界防火墙拦截，EVAL-011）
    ACTIVE → COMPLETED               （用户主动接管）

非法转换由确定性引擎拦截（AI只能建议状态转换不得直接执行）。
"""

from enum import StrEnum


class AvatarState(StrEnum):
    """破冰态状态机。"""
    INITIATING = "initiating"    # 初始化中
    ACTIVE = "active"            # AI替身活跃
    TAKEN_OVER = "taken_over"    # 已被真人接管
    MELTED_DOWN = "melted_down"  # 暴露熔断
    BLOCKED = "blocked"          # 越界拦截
    COMPLETED = "completed"      # 正常完成


# 合法状态转换表（硬规则#44：显式定义）
VALID_TRANSITIONS: dict[AvatarState, frozenset[AvatarState]] = {
    AvatarState.INITIATING: frozenset({AvatarState.ACTIVE}),
    AvatarState.ACTIVE: frozenset({
        AvatarState.TAKEN_OVER,
        AvatarState.MELTED_DOWN,
        AvatarState.BLOCKED,
        AvatarState.COMPLETED,
    }),
    # 终态：不允许再转换
    AvatarState.TAKEN_OVER: frozenset(),
    AvatarState.MELTED_DOWN: frozenset(),
    AvatarState.BLOCKED: frozenset(),
    AvatarState.COMPLETED: frozenset(),
}

# 终态集合
TERMINAL_STATES: frozenset[AvatarState] = frozenset({
    AvatarState.TAKEN_OVER,
    AvatarState.MELTED_DOWN,
    AvatarState.BLOCKED,
    AvatarState.COMPLETED,
})

# 轮次限制（REQ-0302：3轮自动接管）
MAX_ROUNDS_BEFORE_TAKEOVER = 3

# 提前接管触发阈值
EARLY_TAKEOVER_CONFIDENCE_THRESHOLD = 0.3  # AI味检测评分>0.7连续2次→提前接管


def is_valid_transition(from_state: AvatarState, to_state: AvatarState) -> bool:
    """检查状态转换是否合法（硬规则#44）。"""
    return to_state in VALID_TRANSITIONS.get(from_state, frozenset())


def is_terminal(state: AvatarState) -> bool:
    """检查是否为终态。"""
    return state in TERMINAL_STATES
