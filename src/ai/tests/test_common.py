"""common模块测试 — 覆盖错误处理器/feature flag/日志。

反向场景覆盖（硬规则#40至少3种异常）：
- 错误处理器：AppError + 未捕获异常 + 无X-Request-ID头
- Feature Flag：未开启→403 + 已开启→通过 + 未知flag→False
"""

from fastapi import FastAPI
from fastapi.testclient import TestClient

from common.errors import (
    AppError,
    LLMTimeoutError,
    SafetyMeltdownError,
    app_error_handler,
    unhandled_error_handler,
)
from common.feature_flags import is_enabled, require_feature
from common.logging_setup import get_logger


class TestErrorHandler:
    """错误处理器测试。"""

    def test_app_error_returns_structured_response(self) -> None:
        """WHEN 抛出AppError, THEN 返回结构化错误（硬规则#53）。"""
        app = FastAPI()
        app.add_exception_handler(AppError, app_error_handler)

        @app.get("/raise")
        async def _raise() -> None:
            raise AppError(code="TEST_ERR", message="测试错误", detail="d", recovery_hint="r")

        with TestClient(app) as client:
            resp = client.get("/raise")
        assert resp.status_code == 500
        body = resp.json()
        assert body["code"] == "TEST_ERR"
        assert body["message"] == "测试错误"
        assert body["detail"] == "d"
        assert body["recovery_hint"] == "r"
        assert "request_id" in body

    def test_llm_timeout_error_status_504(self) -> None:
        """WHEN LLM超时, THEN 返回504+降级提示。"""
        err = LLMTimeoutError(scene="onboarding")
        assert err.status_code == 504
        assert err.code == "LLM_TIMEOUT"

    def test_safety_meltdown_status_451(self) -> None:
        """WHEN 触发安全熔断, THEN 返回451+援助热线（P14）。"""
        err = SafetyMeltdownError()
        assert err.status_code == 451
        assert "400-161-9995" in err.recovery_hint

    def test_unhandled_error_hides_stack(self) -> None:
        """WHEN 未捕获异常, THEN 返回500且不泄露堆栈。"""
        app = FastAPI()
        app.add_exception_handler(Exception, unhandled_error_handler)

        @app.get("/crash")
        async def _crash() -> None:
            raise RuntimeError("内部秘密错误")

        with TestClient(app, raise_server_exceptions=False) as client:
            resp = client.get("/crash")
        assert resp.status_code == 500
        body = resp.json()
        assert body["code"] == "INTERNAL_ERROR"
        assert "秘密" not in str(body)  # 不泄露原始错误信息


class TestFeatureFlags:
    """Feature Flag测试（硬规则#10）。"""

    def test_unknown_flag_returns_false(self) -> None:
        """WHEN 查询不存在的flag, THEN 返回False（安全默认）。"""
        assert is_enabled("feature_nonexistent") is False

    def test_safety_meltdown_default_true(self) -> None:
        """WHEN 查询安全熔断flag, THEN 默认True（P14强制）。"""
        assert is_enabled("feature_safety_meltdown") is True

    def test_require_feature_rejects_disabled(self) -> None:
        """WHEN 未开启的feature被调用, THEN 抛403。"""
        from fastapi import HTTPException

        try:
            require_feature("feature_nonexistent")
            msg = "应抛出HTTPException"
            raise AssertionError(msg)
        except HTTPException as e:
            assert e.status_code == 403
            assert e.detail["code"] == "FEATURE_DISABLED"


class TestLogging:
    """日志器测试。"""

    def test_get_logger_singleton(self) -> None:
        """WHEN 多次获取logger, THEN 返回同一实例。"""
        log1 = get_logger()
        log2 = get_logger()
        assert log1 is log2
