"""引导对话状态机测试 — 硬规则#44 + REQ-0101。

对应 EVAL-002（边界：3次"不知道"→轻量模式）。
反向场景覆盖（硬规则#40至少3种异常）：
- 非法状态转换 → ValueError
- 跳过关键词累计 → 轻量模式触发
- 完成条件不满足 → is_complete=False
"""

import pytest

from persona_engine.onboarding.state import (
    INTEREST_DIMENSIONS,
    LIGHTWEIGHT_DIMENSIONS,
    MIN_ROUNDS_FULL,
    OnboardingSession,
    OnboardingState,
)


class TestOnboardingState:
    """状态机转换测试（硬规则#44）。"""

    def test_init_to_chatting_valid(self) -> None:
        """WHEN INIT→CHATTING, THEN 转换成功。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        assert session.state == OnboardingState.CHATTING

    def test_init_to_completed_invalid(self) -> None:
        """WHEN INIT→COMPLETED(跳过对话), THEN 抛ValueError。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        with pytest.raises(ValueError, match="非法状态转换"):
            session.transition_to(OnboardingState.COMPLETED)

    def test_completed_is_terminal(self) -> None:
        """WHEN 从COMPLETED转换, THEN 抛ValueError（终态）。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.transition_to(OnboardingState.COMPLETED)
        with pytest.raises(ValueError):
            session.transition_to(OnboardingState.CHATTING)


class TestSkipDetection:
    """跳过关键词检测（EVAL-002边界场景）。"""

    def test_skip_keyword_increments_counter(self) -> None:
        """WHEN 用户回复"不知道", THEN 连续跳过计数+1。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.add_round(user_msg="不知道", ai_msg="那我们换个话题")
        assert session.consecutive_skip_count == 1

    def test_three_skips_triggers_lightweight(self) -> None:
        """WHEN 连续3次"不知道", THEN 触发轻量模式（EVAL-002）。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        for _ in range(3):
            session.add_round(user_msg="不知道", ai_msg="好的")
        assert session.is_skip_threshold_reached() is True
        session.transition_to(OnboardingState.LIGHTWEIGHT)
        assert session.state == OnboardingState.LIGHTWEIGHT

    def test_non_skip_resets_counter(self) -> None:
        """WHEN 用户正常回复, THEN 连续跳过计数归零。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.add_round(user_msg="不知道", ai_msg="ok")
        session.add_round(user_msg="我喜欢看电影", ai_msg="诺兰的？")
        assert session.consecutive_skip_count == 0


class TestCompletion:
    """完成条件测试。"""

    def test_full_mode_completion(self) -> None:
        """WHEN 10轮+5维度, THEN 完整模式完成。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        for dim in INTEREST_DIMENSIONS:
            session.add_round(user_msg=f"聊{dim}", ai_msg="ok", dimension=dim)
        # 补足轮次到10
        for _ in range(MIN_ROUNDS_FULL - len(INTEREST_DIMENSIONS)):
            session.add_round(user_msg="继续", ai_msg="ok")
        assert session.is_complete() is True

    def test_incomplete_when_rounds_insufficient(self) -> None:
        """WHEN 轮次不足, THEN 未完成。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.add_round(user_msg="hi", ai_msg="hi", dimension="hobby")
        assert session.is_complete() is False

    def test_lightweight_mode_targets_3_dimensions(self) -> None:
        """WHEN 轻量模式, THEN 目标维度为3个核心维度。"""
        session = OnboardingSession(session_id="s1", user_id="u1")
        session.transition_to(OnboardingState.CHATTING)
        session.transition_to(OnboardingState.LIGHTWEIGHT)
        assert session.target_dimensions() == LIGHTWEIGHT_DIMENSIONS
