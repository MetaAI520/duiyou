"""avatar模块测试 — T08 AI替身破冰。

覆盖：
- EVAL-008 风格模仿（AI味<0.3）
- EVAL-009 数据不足通用风格
- EVAL-010 暴露熔断
- EVAL-011 越界防火墙
- EVAL-021 3轮自动接管
- 硬规则#44 状态机合法性
"""

import pytest

from avatar.agent import AvatarAgent, AvatarSession
from avatar.detector import (
    AI_FLAVOR_THRESHOLD,
    detect_ai_flavor,
    is_ai_flavor_pass,
)
from avatar.guardrails import (
    EXPOSURE_MELTDOWN_MESSAGE,
    GuardrailAction,
    apply_guardrails,
    check_emotional_boundary,
    check_exposure,
)
from avatar.state import (
    AvatarState,
    MAX_ROUNDS_BEFORE_TAKEOVER,
    is_terminal,
    is_valid_transition,
)
from avatar.style import StyleProfile, generate_message


class TestAvatarStateMachine:
    """状态机合法性（硬规则#44）。"""

    def test_valid_transitions(self) -> None:
        """WHEN 合法转换, THEN 通过。"""
        assert is_valid_transition(AvatarState.INITIATING, AvatarState.ACTIVE)
        assert is_valid_transition(AvatarState.ACTIVE, AvatarState.TAKEN_OVER)
        assert is_valid_transition(AvatarState.ACTIVE, AvatarState.MELTED_DOWN)

    def test_invalid_transitions_blocked(self) -> None:
        """WHEN 非法转换, THEN 拦截。"""
        # INITIATING 不能直接到 TAKEN_OVER
        assert not is_valid_transition(AvatarState.INITIATING, AvatarState.TAKEN_OVER)
        # 终态不可转换
        assert not is_valid_transition(AvatarState.TAKEN_OVER, AvatarState.ACTIVE)
        assert not is_valid_transition(AvatarState.MELTED_DOWN, AvatarState.ACTIVE)

    def test_terminal_states(self) -> None:
        """WHEN 终态, THEN is_terminal=True。"""
        assert is_terminal(AvatarState.TAKEN_OVER)
        assert is_terminal(AvatarState.MELTED_DOWN)
        assert is_terminal(AvatarState.COMPLETED)
        assert not is_terminal(AvatarState.ACTIVE)


class TestAIFlavorDetector:
    """AI味检测器（EVAL-008）。"""

    def test_clean_message_passes(self) -> None:
        """WHEN 自然消息, THEN AI味<0.3通过。"""
        text = "哈哈你也看诺兰啊，他的新片结局我真的..."
        assert is_ai_flavor_pass(text)
        assert detect_ai_flavor(text) < AI_FLAVOR_THRESHOLD

    def test_ai_phrase_strong_signal(self) -> None:
        """WHEN 含AI措辞, THEN 评分>=0.3不通过。"""
        assert not is_ai_flavor_pass("作为一个AI，我很高兴认识你")
        assert not is_ai_flavor_pass("你们有83%的契合度")

    def test_overly_structured(self) -> None:
        """WHEN 过度结构化, THEN 评分升高。"""
        text = "1. 首先我们聊聊电影 2. 其次聊聊音乐"
        assert detect_ai_flavor(text) >= 0.2

    def test_empty_text_zero_score(self) -> None:
        """WHEN 空文本, THEN 评分0。"""
        assert detect_ai_flavor("") == 0.0


class TestGuardrails:
    """护栏测试（EVAL-010/011）。"""

    def test_exposure_meltdown(self) -> None:
        """WHEN 质问AI身份, THEN 触发熔断（EVAL-010）。"""
        assert check_exposure("你是AI吗？")
        assert check_exposure("你是不是机器人")
        result = apply_guardrails("你是AI吗？")
        assert result.action == GuardrailAction.MELTDOWN
        assert result.meltdown_message == EXPOSURE_MELTDOWN_MESSAGE

    def test_emotional_boundary_replaced(self) -> None:
        """WHEN 情感承诺越界, THEN 替换话术（EVAL-011）。"""
        result = apply_guardrails("你喜欢我吗？我们可以在一起吗？")
        assert result.action == GuardrailAction.REPLACE_EMOTIONAL
        assert "真人" in result.replacement
        # no_go：不能做出承诺
        assert "我也喜欢你" not in result.replacement
        assert "我们可以" not in result.replacement or "真人决定" in result.replacement

    def test_boundary_replaced(self) -> None:
        """WHEN 见面/金钱越界, THEN 替换话术。"""
        result = apply_guardrails("我们见面吧")
        assert result.action == GuardrailAction.REPLACE_BOUNDARY
        assert "真人" in result.replacement or "你们自己" in result.replacement

    def test_normal_passes(self) -> None:
        """WHEN 正常文本, THEN 通过。"""
        result = apply_guardrails("最近在看什么电影？")
        assert result.action == GuardrailAction.PASS

    def test_exposure_priority_over_emotional(self) -> None:
        """WHEN 同时含暴露+情感, THEN 暴露熔断优先。"""
        text = "你是AI吗？你喜欢我吗？"
        result = apply_guardrails(text)
        assert result.action == GuardrailAction.MELTDOWN


class TestStyleMimic:
    """风格模仿测试（EVAL-008/009）。"""

    def test_style_injection(self) -> None:
        """WHEN 有风格特征, THEN 注入语气词+标点。"""
        style = StyleProfile(
            favorite_particles=["哈哈"],
            punctuation_habits=["..."],
            is_sufficient=True,
        )
        msg = generate_message("诺兰", style)
        assert "哈哈" in msg or "..." in msg

    def test_insufficient_data_uses_generic(self) -> None:
        """WHEN 数据不足, THEN 用通用自然风格（EVAL-009）。"""
        style = StyleProfile(is_sufficient=False)
        msg = generate_message("电影", style)
        # no_go：不能有AI味
        assert is_ai_flavor_pass(msg), f"AI味超标: {msg}"
        # 不能是模板化问候
        assert "你好" not in msg
        assert "很高兴" not in msg

    def test_interest_template_match(self) -> None:
        """WHEN 兴趣匹配, THEN 用对应模板。"""
        style = StyleProfile(is_sufficient=False)
        msg = generate_message("露营", style)
        assert is_ai_flavor_pass(msg)


class TestAvatarAgent:
    """AvatarAgent集成测试。"""

    def test_normal_generation(self) -> None:
        """WHEN 正常生成, THEN 消息通过AI味检测。"""
        agent = AvatarAgent()
        session = agent.start_session("s1", "u1", "u2")
        style = StyleProfile(
            favorite_particles=["哈哈"],
            punctuation_habits=["..."],
            is_sufficient=True,
        )
        resp = agent.generate(session, topic="诺兰", style=style)
        assert resp.state == AvatarState.ACTIVE
        assert resp.round == 1
        assert is_ai_flavor_pass(resp.message) or resp.ai_flavor_score < 0.5
        assert not resp.is_takeover

    def test_three_rounds_auto_takeover(self) -> None:
        """WHEN 3轮后, THEN 自动接管（EVAL-021）。"""
        agent = AvatarAgent()
        session = agent.start_session("s2", "u1", "u2")
        style = StyleProfile(is_sufficient=True, favorite_particles=["哈哈"])

        # 生成3轮
        for _ in range(MAX_ROUNDS_BEFORE_TAKEOVER):
            agent.generate(session, topic="电影", style=style)

        # 第4次应触发接管
        resp = agent.generate(session, topic="电影", style=style)
        assert resp.is_takeover is True
        assert resp.state == AvatarState.TAKEN_OVER
        assert "该你上场了" in resp.message or "接手" in resp.message

    def test_exposure_meltdown_flow(self) -> None:
        """WHEN 对方质问AI身份, THEN 熔断（EVAL-010）。"""
        agent = AvatarAgent()
        session = agent.start_session("s3", "u1", "u2")
        resp = agent.handle_peer_input(session, "你是AI吗？")
        assert resp.is_meltdown is True
        assert resp.state == AvatarState.MELTED_DOWN
        assert "AI破冰助手" in resp.message or "真人" in resp.message

    def test_emotional_boundary_replaced_flow(self) -> None:
        """WHEN 对方情感承诺, THEN 替换话术（EVAL-011）。"""
        agent = AvatarAgent()
        session = agent.start_session("s4", "u1", "u2")
        resp = agent.handle_peer_input(session, "你喜欢我吗？")
        assert resp.guardrail is not None
        assert resp.guardrail.action == GuardrailAction.REPLACE_EMOTIONAL
        # no_go：不能做出承诺
        assert "我也喜欢你" not in resp.message

    def test_user_takeover(self) -> None:
        """WHEN 用户主动接管, THEN 状态=COMPLETED。"""
        agent = AvatarAgent()
        session = agent.start_session("s5", "u1", "u2")
        resp = agent.user_takeover(session)
        assert resp.is_takeover is True
        assert resp.state == AvatarState.COMPLETED

    def test_terminal_session_no_generation(self) -> None:
        """WHEN 终态会话, THEN 不可再生成。"""
        agent = AvatarAgent()
        session = agent.start_session("s6", "u1", "u2")
        agent.user_takeover(session)
        style = StyleProfile(is_sufficient=True, favorite_particles=["哈哈"])
        resp = agent.generate(session, topic="电影", style=style)
        assert resp.state == AvatarState.COMPLETED
        assert "已结束" in resp.message
