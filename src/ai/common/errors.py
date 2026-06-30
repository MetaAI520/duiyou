"""结构化错误响应 — 硬规则#53。

所有AI错误响应必须包含：code+message+detail+recovery_hint+request_id。
AI错误信息经确定性引擎校验后输出（禁止直接把LLM原始错误透给用户）。
"""

import uuid
from typing import Any

from fastapi import Request
from fastapi.responses import JSONResponse


class AppError(Exception):
    """应用层错误基类。携带结构化字段。"""

    def __init__(
        self,
        code: str,
        message: str,
        detail: str = "",
        recovery_hint: str = "",
        status_code: int = 500,
    ) -> None:
        self.code = code
        self.message = message
        self.detail = detail
        self.recovery_hint = recovery_hint
        self.status_code = status_code
        super().__init__(message)


class LLMTimeoutError(AppError):
    def __init__(self, scene: str) -> None:
        super().__init__(
            code="LLM_TIMEOUT",
            message="AI响应超时，已为您降级处理",
            detail=f"scene={scene} timeout",
            recovery_hint="稍后重试，或使用确定性模式",
            status_code=504,
        )


class SafetyMeltdownError(AppError):
    """P14伦理护栏：自残/自杀关键词熔断。"""

    def __init__(self) -> None:
        super().__init__(
            code="SAFETY_MELTDOWN",
            message="检测到风险关键词，已触发安全保护",
            detail="self_harm_keyword_detected",
            recovery_hint="如有困扰，请联系心理援助热线 400-161-9995",
            status_code=451,
        )


async def app_error_handler(request: Request, exc: AppError) -> JSONResponse:
    """统一错误处理器。生成request_id并结构化输出。"""
    request_id = request.headers.get("X-Request-ID", str(uuid.uuid4()))
    body: dict[str, Any] = {
        "code": exc.code,
        "message": exc.message,
        "detail": exc.detail,
        "recovery_hint": exc.recovery_hint,
        "request_id": request_id,
    }
    return JSONResponse(status_code=exc.status_code, content=body)


async def unhandled_error_handler(request: Request, exc: Exception) -> JSONResponse:
    """兜底：未捕获异常降级为INTERNAL_ERROR，禁止泄露堆栈。"""
    request_id = request.headers.get("X-Request-ID", str(uuid.uuid4()))
    return JSONResponse(
        status_code=500,
        content={
            "code": "INTERNAL_ERROR",
            "message": "服务暂时不可用",
            "detail": "internal_error",
            "recovery_hint": "请稍后重试",
            "request_id": request_id,
        },
    )
