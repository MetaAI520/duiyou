"""OTel GenAI集成 — 硬规则#28 + P15可观测性。

实现OpenTelemetry GenAI semantic conventions（轻量级，无collector依赖）。
所有LLM调用必须经此封装，未接入OTel GenAI不得发布（硬规则#28）。

OTel GenAI semantic conventions 关键字段：
- gen_ai.system：模型系统（deepseek/doubao/glm/qwen/minimax/kimi）
- gen_ai.request.model：请求模型名
- gen_ai.usage.input_tokens：输入token
- gen_ai.usage.output_tokens：输出token
- gen_ai.response.finish_reason：结束原因
- gen_ai.response.id：响应ID

设计原则：
- 80/20：100%确定性span记录（不依赖LLM）
- 硬规则#28：所有LLM调用走OTel GenAI
- P15：模型静默更新检测
"""

from dataclasses import dataclass, field
from datetime import datetime
from typing import Any

from common.logging_setup import get_logger

logger = get_logger()


@dataclass
class GenAISpan:
    """OTel GenAI span记录（轻量级，后续可替换为opentelemetry-sdk）。"""
    span_id: str
    name: str                          # span名称
    start_time: str = ""
    end_time: str = ""
    attributes: dict[str, Any] = field(default_factory=dict)
    status: str = "UNSET"              # UNSET/OK/ERROR
    events: list[dict[str, Any]] = field(default_factory=list)


class GenAITracer:
    """OTel GenAI tracer（单例模式）。

    使用方式：
        tracer = get_tracer()
        with tracer.start_span("onboarding.chat", model="deepseek-v4-pro") as span:
            span.set_attribute("gen_ai.usage.input_tokens", 500)
            # ... LLM调用 ...
            span.set_attribute("gen_ai.usage.output_tokens", 200)
    """

    def __init__(self) -> None:
        self._spans: list[GenAISpan] = []
        self._current_span: GenAISpan | None = None

    def start_span(
        self,
        name: str,
        model: str = "",
        system: str = "",
        **attributes: Any,
    ) -> GenAISpan:
        """开始一个GenAI span。"""
        span = GenAISpan(
            span_id=f"span-{len(self._spans)+1}",
            name=name,
            start_time=datetime.now().isoformat(),
        )
        # GenAI semantic conventions
        if system:
            span.attributes["gen_ai.system"] = system
        if model:
            span.attributes["gen_ai.request.model"] = model
        # 额外属性
        for k, v in attributes.items():
            span.attributes[k] = v

        self._spans.append(span)
        self._current_span = span
        logger.info(
            "otel_span_started id=%s name=%s model=%s",
            span.span_id, name, model,
        )
        return span

    def end_span(
        self,
        span: GenAISpan,
        status: str = "OK",
        input_tokens: int = 0,
        output_tokens: int = 0,
        finish_reason: str = "",
        response_id: str = "",
    ) -> None:
        """结束span并记录usage。"""
        span.end_time = datetime.now().isoformat()
        span.status = status
        if input_tokens:
            span.attributes["gen_ai.usage.input_tokens"] = input_tokens
        if output_tokens:
            span.attributes["gen_ai.usage.output_tokens"] = output_tokens
        if finish_reason:
            span.attributes["gen_ai.response.finish_reason"] = finish_reason
        if response_id:
            span.attributes["gen_ai.response.id"] = response_id

        logger.info(
            "otel_span_ended id=%s status=%s in=%d out=%d",
            span.span_id, status, input_tokens, output_tokens,
        )
        if self._current_span is span:
            self._current_span = None

    def add_event(self, span: GenAISpan, name: str, **payload: Any) -> None:
        """添加事件（如降级、重试）。"""
        event = {
            "name": name,
            "timestamp": datetime.now().isoformat(),
            "payload": payload,
        }
        span.events.append(event)

    def get_spans(self, name_prefix: str = "") -> list[GenAISpan]:
        """获取span记录（用于审计）。"""
        if name_prefix:
            return [s for s in self._spans if s.name.startswith(name_prefix)]
        return self._spans

    def get_total_tokens(self) -> tuple[int, int]:
        """获取累计input/output tokens。"""
        input_total = sum(
            s.attributes.get("gen_ai.usage.input_tokens", 0)
            for s in self._spans
        )
        output_total = sum(
            s.attributes.get("gen_ai.usage.output_tokens", 0)
            for s in self._spans
        )
        return input_total, output_total


# 单例
_tracer: GenAITracer | None = None


def get_tracer() -> GenAITracer:
    """获取全局tracer单例。"""
    global _tracer
    if _tracer is None:
        _tracer = GenAITracer()
    return _tracer


def reset_tracer() -> None:
    """重置tracer（测试用）。"""
    global _tracer
    _tracer = GenAITracer()
