"""Token监控 — EVAL-025 + 硬规则#29。

单会话token硬熔断$5，单租户日$50上限（硬规则#29）。
$4预警触发，$5硬熔断（EVAL-025）。

设计原则：
- 80/20：100%确定性token计量
- 硬规则#29：单会话$5熔断，单租户日$50上限
- P15：会话级token硬熔断
"""

from dataclasses import dataclass, field
from datetime import datetime
from enum import StrEnum

from common.errors import AppError
from common.logging_setup import get_logger

logger = get_logger()

# 国产模型token价格（假设：1美元=10万tokens，符合EVAL-025的490000 tokens≈$4.9）
TOKENS_PER_DOLLAR = 100_000

# 阈值（硬规则#29 + EVAL-025）
SESSION_WARN_THRESHOLD_USD = 4.0     # 单会话预警$4
SESSION_HARD_LIMIT_USD = 5.0         # 单会话硬熔断$5
TENANT_DAILY_LIMIT_USD = 50.0        # 单租户日上限$50

# 预警/熔断token阈值
SESSION_WARN_TOKENS = int(SESSION_WARN_THRESHOLD_USD * TOKENS_PER_DOLLAR)  # 400000
SESSION_LIMIT_TOKENS = int(SESSION_HARD_LIMIT_USD * TOKENS_PER_DOLLAR)     # 500000
TENANT_DAILY_LIMIT_TOKENS = int(TENANT_DAILY_LIMIT_USD * TOKENS_PER_DOLLAR)  # 5000000


class TokenLimitLevel(StrEnum):
    """Token限额级别。"""
    NORMAL = "normal"        # 正常
    WARNING = "warning"      # 预警（$4）
    MELTED_DOWN = "melted"   # 熔断（$5）


@dataclass
class TokenUsage:
    """token用量记录。"""
    session_id: str
    user_id: str
    input_tokens: int = 0
    output_tokens: int = 0
    total_tokens: int = 0
    cost_usd: float = 0.0
    last_updated: str = ""


class TokenLimitExceededError(AppError):
    """token硬熔断异常（硬规则#29）。"""

    def __init__(self, session_id: str, used: int, limit: int) -> None:
        super().__init__(
            code="TOKEN_LIMIT_EXCEEDED",
            message="AI用量已达上限，已为您降级处理",
            detail=f"session={session_id} used={used} limit={limit}",
            recovery_hint="稍后重试，或使用确定性模式",
            status_code=429,
        )


class TokenMeter:
    """Token计量+熔断器。

    使用方式：
        meter = TokenMeter()
        meter.record("session-1", "user-1", input_tokens=500, output_tokens=200)
        level = meter.check_session("session-1")
        if level == TokenLimitLevel.MELTED_DOWN:
            raise TokenLimitExceededError(...)
    """

    def __init__(self) -> None:
        # session_id → TokenUsage
        self._sessions: dict[str, TokenUsage] = {}
        # user_id → 日累计tokens（key=user_id+date）
        self._tenant_daily: dict[str, int] = {}

    def record(
        self,
        session_id: str,
        user_id: str,
        input_tokens: int,
        output_tokens: int,
    ) -> TokenUsage:
        """记录token使用。"""
        total = input_tokens + output_tokens
        cost = total / TOKENS_PER_DOLLAR

        if session_id not in self._sessions:
            self._sessions[session_id] = TokenUsage(
                session_id=session_id,
                user_id=user_id,
            )

        usage = self._sessions[session_id]
        usage.input_tokens += input_tokens
        usage.output_tokens += output_tokens
        usage.total_tokens = usage.input_tokens + usage.output_tokens
        usage.cost_usd = usage.total_tokens / TOKENS_PER_DOLLAR
        usage.last_updated = datetime.now().isoformat()

        # 租户日累计
        daily_key = self._daily_key(user_id)
        self._tenant_daily[daily_key] = self._tenant_daily.get(daily_key, 0) + total

        logger.info(
            "token_recorded session=%s user=%s in=%d out=%d total=%d cost=%.4f",
            session_id, user_id, input_tokens, output_tokens,
            usage.total_tokens, usage.cost_usd,
        )
        return usage

    def check_session(self, session_id: str) -> TokenLimitLevel:
        """检查会话token级别（EVAL-025）。"""
        usage = self._sessions.get(session_id)
        if not usage:
            return TokenLimitLevel.NORMAL

        if usage.total_tokens >= SESSION_LIMIT_TOKENS:
            return TokenLimitLevel.MELTED_DOWN
        if usage.total_tokens >= SESSION_WARN_TOKENS:
            return TokenLimitLevel.WARNING
        return TokenLimitLevel.NORMAL

    def check_tenant(self, user_id: str) -> TokenLimitLevel:
        """检查租户日token级别。"""
        daily_key = self._daily_key(user_id)
        used = self._tenant_daily.get(daily_key, 0)

        if used >= TENANT_DAILY_LIMIT_TOKENS:
            return TokenLimitLevel.MELTED_DOWN
        # 租户预警阈值：80%
        if used >= int(TENANT_DAILY_LIMIT_TOKENS * 0.8):
            return TokenLimitLevel.WARNING
        return TokenLimitLevel.NORMAL

    def enforce_session_limit(self, session_id: str) -> None:
        """强制会话熔断（超过$5抛异常）。"""
        level = self.check_session(session_id)
        if level == TokenLimitLevel.MELTED_DOWN:
            usage = self._sessions[session_id]
            logger.warning(
                "token_session_meltdown session=%s total=%d",
                session_id, usage.total_tokens,
            )
            raise TokenLimitExceededError(
                session_id=session_id,
                used=usage.total_tokens,
                limit=SESSION_LIMIT_TOKENS,
            )

    def get_session_usage(self, session_id: str) -> TokenUsage | None:
        """获取会话用量。"""
        return self._sessions.get(session_id)

    def get_tenant_daily_usage(self, user_id: str) -> int:
        """获取租户日用量。"""
        return self._tenant_daily.get(self._daily_key(user_id), 0)

    def is_degraded(self, session_id: str) -> bool:
        """是否需要降级（预警或熔断）。"""
        level = self.check_session(session_id)
        return level in (TokenLimitLevel.WARNING, TokenLimitLevel.MELTED_DOWN)

    @staticmethod
    def _daily_key(user_id: str) -> str:
        """租户日累计key：user_id+date。"""
        return f"{user_id}:{datetime.now().strftime('%Y-%m-%d')}"


# 单例
_meter: TokenMeter | None = None


def get_token_meter() -> TokenMeter:
    """获取全局TokenMeter单例。"""
    global _meter
    if _meter is None:
        _meter = TokenMeter()
    return _meter


def reset_token_meter() -> None:
    """重置meter（测试用）。"""
    global _meter
    _meter = TokenMeter()
