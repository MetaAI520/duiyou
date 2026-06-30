"""LLM客户端测试 — 覆盖预算熔断/Mock客户端/会话隔离。

对应验收：
- 硬规则#29：单会话$5硬熔断
- EVAL-025：$4预警/$5熔断
- A11 模型中立：接口与供应商解耦
"""

import pytest

from common.errors import AppError
from common.llm_client import (
    LLMClient,
    LLMMessage,
    LLMResponse,
    MockLLMClient,
    SessionBudget,
    get_session_budget,
)


class TestSessionBudget:
    """会话预算测试（硬规则#29）。"""

    def test_normal_charge_under_limit(self) -> None:
        """WHEN 正常扣费未超限, THEN 累计金额正确。"""
        budget = SessionBudget(session_id="s1", hard_limit_cents=500)
        budget.charge(tokens_input=1000, tokens_output=500, model="deepseek")
        # 1000*0.001/1000*100 + 500*0.002/1000*100 = 0.1 + 0.1 = 0.2 美分
        assert budget.spent_cents == pytest.approx(0.2)

    def test_hard_meltdown_at_5_dollars(self) -> None:
        """WHEN 累计超过$5(500美分), THEN 抛TOKEN_BUDGET_EXCEEDED。"""
        budget = SessionBudget(session_id="s1", hard_limit_cents=500)
        # 模拟已花费499美分
        budget.spent_cents = 499.0
        # 一次大额扣费触发熔断
        with pytest.raises(AppError) as exc_info:
            budget.charge(tokens_input=100000, tokens_output=100000, model="deepseek")
        assert exc_info.value.code == "TOKEN_BUDGET_EXCEEDED"
        assert exc_info.value.status_code == 429

    def test_session_isolation(self) -> None:
        """WHEN 不同session, THEN 预算独立。"""
        b1 = get_session_budget("session-A")
        b2 = get_session_budget("session-B")
        assert b1 is not b2
        b1.spent_cents = 100
        assert b2.spent_cents == 0


class TestMockLLMClient:
    """Mock客户端测试。"""

    def test_chat_completion_returns_response(self) -> None:
        """WHEN 调用Mock客户端, THEN 返回LLMResponse。"""
        client = MockLLMClient(response_content="你好呀")
        messages = [LLMMessage(role="user", content="嗨")]
        resp = client.chat_completion(messages, scene="onboarding", session_id="s1")
        assert isinstance(resp, LLMResponse)
        assert resp.content == "你好呀"
        assert resp.scene == "onboarding"
        assert resp.model == "mock-model"
        assert client.call_count == 1

    def test_chat_completion_is_llm_client(self) -> None:
        """WHEN 实例化MockLLMClient, THEN 是LLMClient子类（A11模型中立）。"""
        client = MockLLMClient()
        assert isinstance(client, LLMClient)

    def test_chat_completion_tracks_tokens(self) -> None:
        """WHEN 调用LLM, THEN 返回token消耗（可观测性）。"""
        client = MockLLMClient(response_content="测试回复")
        messages = [
            LLMMessage(role="system", content="你是引导助手"),
            LLMMessage(role="user", content="你好"),
        ]
        resp = client.chat_completion(messages, scene="test", session_id="s1")
        assert resp.tokens_input > 0
        assert resp.tokens_output > 0
