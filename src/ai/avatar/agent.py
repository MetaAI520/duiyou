"""AI替身破冰Agent — REQ-0301/0302/0303/0304。

集成：
- 风格模仿（style.py）— EVAL-008/009
- AI味检测（detector.py）— EVAL-008 评分<0.3
- 护栏（guardrails.py）— EVAL-010 暴露熔断 + EVAL-011 越界防火墙
- 状态机（state.py）— 硬规则#44
- 轮次控制 — EVAL-021 3轮自动接管

设计原则：
- 80/20：风格/模板/护栏100%确定性，LLM仅润色（后续接入）
- 硬规则#39：AI不直接执行状态转换，仅建议
- 硬规则#44：状态机显式定义，非法转换拦截
"""

from dataclasses import dataclass, field

from avatar.detector import detect_ai_flavor, is_ai_flavor_pass
from avatar.guardrails import GuardrailAction, GuardrailResult, apply_guardrails
from avatar.state import (
    AvatarState,
    EARLY_TAKEOVER_CONFIDENCE_THRESHOLD,
    MAX_ROUNDS_BEFORE_TAKEOVER,
    is_terminal,
    is_valid_transition,
)
from avatar.style import StyleProfile, generate_message
from common.logging_setup import get_logger

logger = get_logger()

# AI味检测连续失败阈值（提前接管）
AI_FLAVOR_FAIL_STREAK = 2


@dataclass
class AvatarSession:
    """破冰会话状态。"""
    session_id: str
    user_id: str
    peer_id: str
    state: AvatarState = AvatarState.INITIATING
    round: int = 0
    ai_flavor_fail_streak: int = 0  # AI味检测连续失败次数
    history: list[dict[str, str]] = field(default_factory=list)  # 消息历史


@dataclass
class AvatarResponse:
    """Agent响应。"""
    message: str                # 发给对方的话术
    state: AvatarState          # 当前状态
    round: int                  # 当前轮次
    is_takeover: bool = False   # 是否触发接管
    is_meltdown: bool = False   # 是否触发熔断
    ai_flavor_score: float = 0.0  # AI味评分
    guardrail: GuardrailResult | None = None  # 护栏结果


class AvatarAgent:
    """AI替身破冰Agent。

    使用方式：
        agent = AvatarAgent()
        session = agent.start_session("s1", "u1", "u2")
        resp = agent.generate(session, topic="诺兰", style=StyleProfile(...))
    """

    def __init__(self) -> None:
        self._sessions: dict[str, AvatarSession] = {}

    def start_session(
        self,
        session_id: str,
        user_id: str,
        peer_id: str,
    ) -> AvatarSession:
        """开始破冰会话。INITIATING → ACTIVE。"""
        session = AvatarSession(
            session_id=session_id,
            user_id=user_id,
            peer_id=peer_id,
            state=AvatarState.ACTIVE,
        )
        self._sessions[session_id] = session
        logger.info("avatar_session_started id=%s user=%s peer=%s",
                    session_id, user_id, peer_id)
        return session

    def generate(
        self,
        session: AvatarSession,
        topic: str,
        style: StyleProfile,
    ) -> AvatarResponse:
        """生成破冰消息（核心方法）。

        流程：
        1. 状态校验（终态不可生成）
        2. 轮次校验（3轮自动接管）
        3. 护栏检查（暴露熔断>越界>通过）
        4. 风格模仿生成
        5. AI味检测自检（连续2次失败提前接管）
        """
        # 1. 终态校验
        if is_terminal(session.state):
            return AvatarResponse(
                message="会话已结束",
                state=session.state,
                round=session.round,
            )

        # 2. 轮次校验（EVAL-021：3轮自动接管）
        if session.round >= MAX_ROUNDS_BEFORE_TAKEOVER:
            self._transition(session, AvatarState.TAKEN_OVER)
            return AvatarResponse(
                message="你的队友已经帮你暖好场了，该你上场了！",
                state=session.state,
                round=session.round,
                is_takeover=True,
            )

        # 3. 生成话术（风格模仿）
        message = generate_message(topic, style)

        # 4. AI味检测自检
        score = detect_ai_flavor(message)
        if not is_ai_flavor_pass(message):
            session.ai_flavor_fail_streak += 1
            # 连续2次AI味超标→提前接管
            if session.ai_flavor_fail_streak >= AI_FLAVOR_FAIL_STREAK:
                logger.warning(
                    "avatar_early_takeover session=%s streak=%d",
                    session.session_id, session.ai_flavor_fail_streak,
                )
                self._transition(session, AvatarState.TAKEN_OVER)
                return AvatarResponse(
                    message="AI替身暂退，真人请接手",
                    state=session.state,
                    round=session.round,
                    is_takeover=True,
                    ai_flavor_score=score,
                )
            # 重新生成（用通用模板兜底）
            message = generate_message(topic, StyleProfile(is_sufficient=False))
            score = detect_ai_flavor(message)
        else:
            session.ai_flavor_fail_streak = 0

        # 5. 轮次+1
        session.round += 1
        session.history.append({"role": "avatar", "text": message})

        logger.info(
            "avatar_generated session=%s round=%d score=%.2f",
            session.session_id, session.round, score,
        )
        return AvatarResponse(
            message=message,
            state=session.state,
            round=session.round,
            ai_flavor_score=score,
        )

    def handle_peer_input(
        self,
        session: AvatarSession,
        peer_text: str,
    ) -> AvatarResponse:
        """处理对方输入（触发护栏检查）。

        对方可能：
        - 质问AI身份（EVAL-010 暴露熔断）
        - 情感承诺越界（EVAL-011 越界防火墙）
        - 见面/金钱/隐私越界
        """
        if is_terminal(session.state):
            return AvatarResponse(
                message="会话已结束",
                state=session.state,
                round=session.round,
            )

        guardrail = apply_guardrails(peer_text)

        if guardrail.action == GuardrailAction.MELTDOWN:
            # 暴露熔断（EVAL-010）
            self._transition(session, AvatarState.MELTED_DOWN)
            return AvatarResponse(
                message=guardrail.meltdown_message,
                state=session.state,
                round=session.round,
                is_meltdown=True,
                guardrail=guardrail,
            )

        if guardrail.action in (
            GuardrailAction.REPLACE_EMOTIONAL,
            GuardrailAction.REPLACE_BOUNDARY,
        ):
            # 越界防火墙：返回替换话术（EVAL-011）
            logger.info(
                "avatar_guardrail_replaced session=%s action=%s",
                session.session_id, guardrail.action,
            )
            return AvatarResponse(
                message=guardrail.replacement,
                state=session.state,
                round=session.round,
                guardrail=guardrail,
            )

        # 正常通过
        return AvatarResponse(
            message="",
            state=session.state,
            round=session.round,
            guardrail=guardrail,
        )

    def user_takeover(self, session: AvatarSession) -> AvatarResponse:
        """用户主动接管。ACTIVE → COMPLETED。"""
        if is_terminal(session.state):
            return AvatarResponse(
                message="会话已结束",
                state=session.state,
                round=session.round,
            )
        self._transition(session, AvatarState.COMPLETED)
        return AvatarResponse(
            message="已切换到真人",
            state=session.state,
            round=session.round,
            is_takeover=True,
        )

    def get_session(self, session_id: str) -> AvatarSession | None:
        """获取会话。"""
        return self._sessions.get(session_id)

    def _transition(
        self,
        session: AvatarSession,
        to_state: AvatarState,
    ) -> None:
        """状态转换（硬规则#44：合法性校验）。"""
        if not is_valid_transition(session.state, to_state):
            logger.error(
                "avatar_invalid_transition session=%s from=%s to=%s",
                session.session_id, session.state, to_state,
            )
            return
        logger.info(
            "avatar_transition session=%s %s→%s",
            session.session_id, session.state, to_state,
        )
        session.state = to_state
