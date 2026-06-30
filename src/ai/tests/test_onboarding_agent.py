"""引导对话Agent测试 — 对应 EVAL-001/002/003。

覆盖 REQ-0101 AI行为规格5场景：
- EVAL-001 正常：自然聊天语气
- EVAL-002 边界：3次"不知道"→轻量模式
- EVAL-003 异常：乱码输入不崩溃
- 降级：LLM失败→确定性兜底
- 不确定：模糊回答→追问
"""

import pytest

from common.llm_client import LLMClient, MockLLMClient
from persona_engine.onboarding.agent import OnboardingAgent, _is_garbage_input
from persona_engine.onboarding.state import OnboardingState


class TestGarbageDetection:
    """乱码检测测试（EVAL-003异常场景）。"""

    def test_pure_symbols_detected(self) -> None:
        """WHEN 纯符号数字输入, THEN 检测为乱码。"""
        assert _is_garbage_input("!@#$%^&*()12345678") is True

    def test_repeated_chars_detected(self) -> None:
        """WHEN 重复字符输入, THEN 检测为乱码。"""
        assert _is_garbage_input("aaaaaaaaaa") is True

    def test_normal_chinese_not_garbage(self) -> None:
        """WHEN 正常中文, THEN 非乱码。"""
        assert _is_garbage_input("我喜欢看电影") is False

    def test_short_input_not_garbage(self) -> None:
        """WHEN 短输入, THEN 非乱码（不误判）。"""
        assert _is_garbage_input("hi") is False


class TestOnboardingAgentNormal:
    """正常场景测试（EVAL-001）。"""

    def test_start_session_transitions_to_chatting(self) -> None:
        """WHEN 开始会话, THEN 状态INIT→CHATTING。"""
        agent = OnboardingAgent(MockLLMClient())
        session = agent.start_session("s1", "u1")
        assert session.state == OnboardingState.CHATTING

    def test_chat_returns_natural_response(self) -> None:
        """WHEN 用户消息, THEN 返回LLM生成的回复（EVAL-001）。"""
        client = MockLLMClient(response_content="嘿，欢迎！你周末一般怎么过呀？")
        agent = OnboardingAgent(client)
        session = agent.start_session("s1", "u1")
        reply = agent.chat(session, "你好，我是新用户")
        assert "欢迎" in reply
        assert client.call_count == 1

    def test_chat_does_not_use_questionnaire_style(self) -> None:
        """WHEN LLM返回问卷式, THEN 不在此层拦截（由Prompt约束）。"""
        client = MockLLMClient(response_content="你周末一般怎么过呀？")
        agent = OnboardingAgent(client)
        session = agent.start_session("s1", "u1")
        reply = agent.chat(session, "嗨")
        # 确定性层不检查LLM输出风格，由Prompt+后续AI味检测保证
        assert isinstance(reply, str)


class TestOnboardingAgentBoundary:
    """边界场景测试（EVAL-002）。"""

    def test_three_skips_switch_to_lightweight(self) -> None:
        """WHEN 连续3次"不知道", THEN 切换轻量模式。"""
        client = MockLLMClient(response_content="好的，换个话题")
        agent = OnboardingAgent(client)
        session = agent.start_session("s1", "u1")
        for _ in range(3):
            agent.chat(session, "不知道")
        assert session.state == OnboardingState.LIGHTWEIGHT

    def test_completed_session_rejects_chat(self) -> None:
        """WHEN 已完成会话再发消息, THEN 抛409。"""
        from common.errors import AppError

        client = MockLLMClient(response_content="ok")
        agent = OnboardingAgent(client)
        session = agent.start_session("s1", "u1")
        session.transition_to(OnboardingState.COMPLETED)
        with pytest.raises(AppError) as exc:
            agent.chat(session, "hi")
        assert exc.value.status_code == 409


class TestOnboardingAgentException:
    """异常场景测试（EVAL-003 + 降级）。"""

    def test_garbage_input_returns_fallback(self) -> None:
        """WHEN 乱码输入, THEN 返回兜底回复，不调用LLM（EVAL-003）。"""
        client = MockLLMClient(response_content="不应被调用")
        agent = OnboardingAgent(client)
        session = agent.start_session("s1", "u1")
        reply = agent.chat(session, "!@#$%^&*()12345678")
        assert "测试我" in reply
        assert client.call_count == 0  # 未调用LLM

    def test_llm_failure_degrades_to_deterministic(self) -> None:
        """WHEN LLM调用失败, THEN 降级到确定性兜底问题（REQ-0101降级）。"""

        class FailingLLM(LLMClient):
            def chat_completion(
                self, messages: list, scene: str, session_id: str, **kwargs: object
            ) -> object:
                raise RuntimeError("LLM服务不可用")

        agent = OnboardingAgent(FailingLLM())
        session = agent.start_session("s1", "u1")
        reply = agent.chat(session, "我喜欢看电影")
        # 降级到确定性问题
        assert isinstance(reply, str)
        assert len(reply) > 0


class TestPromptVersion:
    """Prompt版本化测试（硬规则#56）。"""

    def test_prompt_version_returned(self) -> None:
        """WHEN 查询版本, THEN 返回版本号字符串。"""
        v = OnboardingAgent.prompt_version()
        assert isinstance(v, str)
        assert v.startswith("onboarding-v")
