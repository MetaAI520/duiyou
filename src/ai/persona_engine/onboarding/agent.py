"""引导对话Agent — 组合LLM+Prompt+状态机。

对应需求：REQ-0101
对应评测：EVAL-001（正常）/EVAL-002（边界）/EVAL-003（异常）
设计原则：
- P6 80/20：80%确定性状态机控制，20%LLM生成对话内容
- 硬规则#17：正向+负向双全（Prompt含质量标准+禁止清单）
- 硬规则#29：每次LLM调用扣费会话预算
- 硬规则#61：增量验证，每轮校验状态
"""

import re

from common.errors import AppError
from common.llm_client import LLMClient, LLMMessage, get_session_budget
from common.logging_setup import get_logger
from persona_engine.onboarding.prompts import (
    DIMENSION_QUESTIONS,
    LIGHTWEIGHT_QUESTIONS,
    PROMPT_VERSION,
    build_system_prompt,
    build_user_garbage_fallback,
)
from persona_engine.onboarding.state import (
    SKIP_KEYWORDS,
    OnboardingSession,
    OnboardingState,
)

logger = get_logger()

# 乱码检测：纯符号/数字（无中文无英文单词）≥10字符
_GARBAGE_PATTERN = re.compile(r"^[^a-zA-Z\u4e00-\u9fa5]{10,}$")


def _is_garbage_input(text: str) -> bool:
    """检测乱码/无意义输入（EVAL-003）。"""
    text = text.strip()
    if len(text) < 2:
        return False
    if _GARBAGE_PATTERN.match(text):
        return True
    # 重复字符占比>80%（如"aaaaaaaaaa"）
    if len(set(text)) <= 3 and len(text) >= 6:
        return True
    return False


class OnboardingAgent:
    """引导对话Agent。

    80%确定性：状态机+维度调度+乱码检测+跳过计数
    20%LLM：自然语言对话内容生成
    """

    SCENE = "onboarding_dialogue"

    def __init__(self, llm_client: LLMClient) -> None:
        self.llm = llm_client

    def start_session(self, session_id: str, user_id: str) -> OnboardingSession:
        """开始引导对话。INIT→CHATTING。"""
        session = OnboardingSession(session_id=session_id, user_id=user_id)
        session.transition_to(OnboardingState.CHATTING)
        logger.info("onboarding_started session=%s user=%s", session_id, user_id)
        return session

    def chat(self, session: OnboardingSession, user_message: str) -> str:
        """处理一轮用户消息，返回AI回复。

        增量验证（硬规则#61）：每步检查点，失败则降级。
        """
        if session.state == OnboardingState.COMPLETED:
            msg = "引导对话已完成"
            raise AppError(code="ONBOARDING_COMPLETED", message=msg, status_code=409)

        # 步骤1：乱码检测（EVAL-003），不调用LLM
        if _is_garbage_input(user_message):
            ai_reply = build_user_garbage_fallback()
            session.add_round(user_message, ai_reply)
            self._check_state_transition(session)
            return ai_reply

        # 步骤2：确定当前应采集维度（跳过关键词不采集）
        is_skip = any(kw in user_message for kw in SKIP_KEYWORDS)
        target_dims = session.target_dimensions()
        uncollected = [d for d in target_dims if d not in session.collected_dimensions]
        current_dim = uncollected[0] if uncollected else target_dims[0]
        # 跳过关键词时不采集维度
        dim_to_collect = None if is_skip else current_dim

        # 步骤3：构建LLM消息
        is_light = session.state == OnboardingState.LIGHTWEIGHT
        questions = LIGHTWEIGHT_QUESTIONS if is_light else DIMENSION_QUESTIONS
        system_prompt = build_system_prompt(is_lightweight=is_light)

        messages = [LLMMessage(role="system", content=system_prompt)]
        for h in session.history:
            messages.append(LLMMessage(role=h["role"], content=h["content"]))
        if not session.history:
            messages.append(LLMMessage(role="assistant", content=questions[current_dim]))
        messages.append(LLMMessage(role="user", content=user_message))

        # 步骤5：调用LLM（20%），失败则降级到确定性
        try:
            resp = self.llm.chat_completion(
                messages=messages,
                scene=self.SCENE,
                session_id=session.session_id,
            )
        except Exception:
            logger.exception("onboarding_llm_failed session=%s", session.session_id)
            ai_reply = questions[current_dim]
            session.add_round(user_message, ai_reply, dimension=dim_to_collect)
            self._check_state_transition(session)
            return ai_reply

        # 步骤6：扣费预算（硬规则#29）
        budget = get_session_budget(session.session_id)
        budget.charge(resp.tokens_input, resp.tokens_output, resp.model)

        # 步骤7：追加历史 + 状态转换检查
        session.add_round(user_message, resp.content, dimension=dim_to_collect)
        self._check_state_transition(session)

        return resp.content

    def _check_state_transition(self, session: OnboardingSession) -> None:
        """增量验证：每轮后检查状态转换条件（硬规则#61）。"""
        # 检查跳过阈值→轻量模式
        if (
            session.is_skip_threshold_reached()
            and session.state == OnboardingState.CHATTING
        ):
            session.transition_to(OnboardingState.LIGHTWEIGHT)
            logger.info("onboarding_lightweight session=%s", session.session_id)
        # 检查完成条件
        if session.is_complete():
            session.transition_to(OnboardingState.COMPLETED)
            logger.info("onboarding_completed session=%s", session.session_id)

    @staticmethod
    def prompt_version() -> str:
        """返回Prompt版本号（硬规则#56）。"""
        return PROMPT_VERSION
