"""LLM客户端抽象 — 队友（duiyou）AI中台。

设计原则：
- P8 研发/运行时模型分离：dev直接调用供应商，prod经模型路由器
- 硬规则#28：所有LLM调用走OTel GenAI（T10完善，此处预留hook）
- 硬规则#29：单会话token硬熔断$5
- 硬规则#46：AI不参与权限判断，权限在确定性层
- A11 模型中立：接口与具体供应商解耦
"""

from abc import ABC, abstractmethod
from dataclasses import dataclass, field
from typing import Literal

from .config import get_settings
from .errors import AppError


@dataclass
class LLMMessage:
    """LLM对话消息。"""
    role: Literal["system", "user", "assistant"]
    content: str


@dataclass
class LLMResponse:
    """LLM响应。携带token消耗与可观测性字段。"""
    content: str
    tokens_input: int
    tokens_output: int
    model: str
    latency_ms: int
    scene: str  # 场景标识（OTel GenAI要求）


@dataclass
class SessionBudget:
    """会话级token预算追踪（硬规则#29）。

    单会话$5硬熔断，$4预警。
    """
    session_id: str
    spent_cents: float = 0.0
    warn_threshold_cents: int = 400  # $4
    hard_limit_cents: int = 500       # $5
    _warned: bool = field(default=False, repr=False)

    def charge(self, tokens_input: int, tokens_output: int, model: str) -> None:
        """扣费。超硬限抛TokenBudgetExceeded。"""
        # 简化定价：input $0.001/1k, output $0.002/1k（按DeepSeek定价）
        cost = (tokens_input * 0.001 + tokens_output * 0.002) / 1000 * 100  # 美分
        self.spent_cents += cost
        if self.spent_cents >= self.hard_limit_cents:
            raise AppError(
                code="TOKEN_BUDGET_EXCEEDED",
                message="本次对话已达预算上限，已为您切换到降级模式",
                detail=f"session={self.session_id} spent={self.spent_cents:.1f}c",
                recovery_hint="稍后重试，或使用确定性模式",
                status_code=429,
            )


class LLMClient(ABC):
    """LLM客户端抽象接口。所有Agent通过此接口调用LLM。"""

    @abstractmethod
    def chat_completion(
        self,
        messages: list[LLMMessage],
        scene: str,
        session_id: str,
        temperature: float = 0.7,
        max_tokens: int = 1024,
    ) -> LLMResponse:
        """同步对话补全。子类实现具体供应商调用。"""
        ...


class MockLLMClient(LLMClient):
    """测试用Mock客户端。返回预设响应，不调用真实API。"""

    def __init__(self, response_content: str = "mock response") -> None:
        self.response_content = response_content
        self.call_count = 0

    def chat_completion(
        self,
        messages: list[LLMMessage],
        scene: str,
        session_id: str,
        temperature: float = 0.7,
        max_tokens: int = 1024,
    ) -> LLMResponse:
        self.call_count += 1
        return LLMResponse(
            content=self.response_content,
            tokens_input=sum(len(m.content) // 4 for m in messages),
            tokens_output=len(self.response_content) // 4,
            model="mock-model",
            latency_ms=10,
            scene=scene,
        )


# 会话预算注册表（进程内，生产环境用Redis）
_session_budgets: dict[str, SessionBudget] = {}


def get_session_budget(session_id: str) -> SessionBudget:
    """获取或创建会话预算。"""
    if session_id not in _session_budgets:
        settings = get_settings()
        _session_budgets[session_id] = SessionBudget(
            session_id=session_id,
            warn_threshold_cents=settings.token_warn_threshold_cents,
            hard_limit_cents=settings.token_budget_per_session_cents,
        )
    return _session_budgets[session_id]
