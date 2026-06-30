"""observability模块测试 — T10 AI可观测性。

覆盖：
- EVAL-025 token熔断（$4预警/$5熔断）
- 硬规则#28 OTel GenAI集成
- P15 模型静默更新检测（KL散度）
- 硬规则#29 单会话$5/单租户日$50
"""

import pytest

from observability.model_monitor import (
    KL_DIVERGENCE_ALERT_THRESHOLD,
    MIN_SAMPLES_FOR_KL,
    ModelMonitor,
)
from observability.otel import GenAITracer, get_tracer, reset_tracer
from observability.token_meter import (
    SESSION_LIMIT_TOKENS,
    SESSION_WARN_TOKENS,
    TENANT_DAILY_LIMIT_TOKENS,
    TOKENS_PER_DOLLAR,
    TokenLimitExceededError,
    TokenLimitLevel,
    TokenMeter,
    get_token_meter,
    reset_token_meter,
)


class TestGenAITracer:
    """OTel GenAI tracer测试（硬规则#28）。"""

    def setup_method(self) -> None:
        reset_tracer()

    def test_span_lifecycle(self) -> None:
        """WHEN start+end span, THEN 记录完整属性。"""
        tracer = get_tracer()
        span = tracer.start_span("onboarding.chat", model="deepseek-v4-pro", system="deepseek")
        tracer.end_span(span, input_tokens=500, output_tokens=200, finish_reason="stop")
        assert span.status == "OK"
        assert span.attributes["gen_ai.request.model"] == "deepseek-v4-pro"
        assert span.attributes["gen_ai.system"] == "deepseek"
        assert span.attributes["gen_ai.usage.input_tokens"] == 500
        assert span.attributes["gen_ai.usage.output_tokens"] == 200

    def test_total_tokens_aggregation(self) -> None:
        """WHEN 多次span, THEN 累计token正确。"""
        tracer = get_tracer()
        s1 = tracer.start_span("call1")
        tracer.end_span(s1, input_tokens=100, output_tokens=50)
        s2 = tracer.start_span("call2")
        tracer.end_span(s2, input_tokens=200, output_tokens=100)
        in_total, out_total = tracer.get_total_tokens()
        assert in_total == 300
        assert out_total == 150

    def test_event_recording(self) -> None:
        """WHEN 添加事件, THEN 记录到span。"""
        tracer = get_tracer()
        span = tracer.start_span("call")
        tracer.add_event(span, "degradation", reason="llm_timeout")
        assert len(span.events) == 1
        assert span.events[0]["name"] == "degradation"

    def test_get_spans_by_prefix(self) -> None:
        """WHEN 按前缀查询, THEN 返回匹配span。"""
        tracer = get_tracer()
        tracer.start_span("onboarding.chat")
        tracer.start_span("match.explain")
        onboarding_spans = tracer.get_spans("onboarding")
        assert len(onboarding_spans) == 1


class TestTokenMeter:
    """Token监控测试（EVAL-025 + 硬规则#29）。"""

    def setup_method(self) -> None:
        reset_token_meter()

    def test_normal_usage(self) -> None:
        """WHEN 正常使用, THEN 级别=NORMAL。"""
        meter = get_token_meter()
        meter.record("s1", "u1", input_tokens=1000, output_tokens=500)
        assert meter.check_session("s1") == TokenLimitLevel.NORMAL

    def test_warning_threshold(self) -> None:
        """WHEN tokens>=400000, THEN 触发预警（EVAL-025 $4）。"""
        meter = get_token_meter()
        # 410000 tokens = $4.1 → 预警
        meter.record("s1", "u1", input_tokens=410000, output_tokens=0)
        assert meter.check_session("s1") == TokenLimitLevel.WARNING

    def test_hard_limit_meltdown(self) -> None:
        """WHEN tokens>=500000, THEN 熔断（EVAL-025 $5）。"""
        meter = get_token_meter()
        # 510000 tokens = $5.1 → 熔断
        meter.record("s1", "u1", input_tokens=510000, output_tokens=0)
        assert meter.check_session("s1") == TokenLimitLevel.MELTED_DOWN

    def test_eval_025_boundary(self) -> None:
        """EVAL-025：490000 tokens → 预警但未熔断。"""
        meter = get_token_meter()
        meter.record("s1", "u1", input_tokens=490000, output_tokens=0)
        level = meter.check_session("s1")
        # 490000 = $4.9，>4预警，<5未熔断
        assert level == TokenLimitLevel.WARNING

    def test_enforce_session_limit_raises(self) -> None:
        """WHEN 超过$5强制熔断, THEN 抛TokenLimitExceededError。"""
        meter = get_token_meter()
        meter.record("s1", "u1", input_tokens=520000, output_tokens=0)
        with pytest.raises(TokenLimitExceededError) as exc_info:
            meter.enforce_session_limit("s1")
        assert exc_info.value.code == "TOKEN_LIMIT_EXCEEDED"
        assert exc_info.value.status_code == 429

    def test_cost_calculation(self) -> None:
        """WHEN 记录token, THEN 成本计算正确。"""
        meter = get_token_meter()
        usage = meter.record("s1", "u1", input_tokens=100000, output_tokens=50000)
        # 150000 tokens / 100000 = $1.5
        assert usage.cost_usd == 1.5
        assert usage.total_tokens == 150000

    def test_tenant_daily_limit(self) -> None:
        """WHEN 租户日用量>=80%, THEN 预警；>=100%, THEN 熔断。"""
        meter = get_token_meter()
        # 80% = 4000000 tokens → 预警
        meter.record("s1", "u1", input_tokens=4000000, output_tokens=0)
        assert meter.check_tenant("u1") == TokenLimitLevel.WARNING
        # 100% = 5000000 tokens → 熔断
        meter.record("s2", "u1", input_tokens=1100000, output_tokens=0)
        assert meter.check_tenant("u1") == TokenLimitLevel.MELTED_DOWN

    def test_is_degraded(self) -> None:
        """WHEN 预警或熔断, THEN is_degraded=True。"""
        meter = get_token_meter()
        meter.record("s1", "u1", input_tokens=420000, output_tokens=0)
        assert meter.is_degraded("s1") is True
        meter.record("s2", "u2", input_tokens=1000, output_tokens=0)
        assert meter.is_degraded("s2") is False


class TestModelMonitor:
    """模型输出分布监控测试（P15）。"""

    def test_insufficient_samples_no_drift(self) -> None:
        """WHEN 样本不足, THEN 不判定漂移。"""
        monitor = ModelMonitor("test-model")
        for _ in range(5):
            monitor.record_baseline("stop", 150, False)
        monitor.record_sample("stop", 160, False)
        report = monitor.check_drift()
        assert report["is_drifted"] is False
        assert report["alert"] == "insufficient_samples"

    def test_no_drift_when_stable(self) -> None:
        """WHEN 分布稳定, THEN 不漂移。"""
        monitor = ModelMonitor("test-model")
        # 建立基线
        for _ in range(50):
            monitor.record_baseline("stop", 150, False)
        # 当前分布与基线一致
        for _ in range(50):
            monitor.record_sample("stop", 150, False)
        report = monitor.check_drift()
        assert report["is_drifted"] is False
        assert report["kl_divergence"] < KL_DIVERGENCE_ALERT_THRESHOLD

    def test_drift_detected_when_distribution_changes(self) -> None:
        """WHEN 分布显著变化, THEN 检测到漂移。"""
        monitor = ModelMonitor("test-model")
        # 基线：100% stop
        for _ in range(50):
            monitor.record_baseline("stop", 150, False)
        # 当前：100% length（分布完全不同）
        for _ in range(50):
            monitor.record_sample("length", 150, False)
        report = monitor.check_drift()
        assert report["is_drifted"] is True
        assert report["kl_divergence"] > KL_DIVERGENCE_ALERT_THRESHOLD

    def test_error_rate_delta(self) -> None:
        """WHEN 错误率变化, THEN 记录delta。"""
        monitor = ModelMonitor("test-model")
        # 基线：0%错误
        for _ in range(50):
            monitor.record_baseline("stop", 150, False)
        # 当前：50%错误
        for i in range(50):
            monitor.record_sample("stop", 150, is_error=(i % 2 == 0))
        report = monitor.check_drift()
        assert report["error_rate_delta"] > 0.3

    def test_reset_current(self) -> None:
        """WHEN reset, THEN 当前分布清零。"""
        monitor = ModelMonitor("test-model")
        for _ in range(50):
            monitor.record_baseline("stop", 150, False)
        for _ in range(10):
            monitor.record_sample("stop", 150, False)
        monitor.reset_current()
        report = monitor.check_drift()
        # 重置后样本不足
        assert report["alert"] == "insufficient_samples"
