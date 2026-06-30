"""persona-engine FastAPI入口 — 队友（duiyou）AI人格引擎。

设计原则：
- P5 Chat-First：以对话为主入口
- 硬规则#10：所有功能behind feature flag
- 硬规则#28：OTel GenAI接入（T10完善）
- 硬规则#35：Agent在沙箱运行，不访问宿主机
- 硬规则#53：错误响应结构化
"""

from fastapi import FastAPI

from common.config import get_settings
from common.errors import AppError, app_error_handler, unhandled_error_handler
from common.feature_flags import is_enabled

from . import SERVICE_NAME, __version__

# Feature Flag名（硬规则#10）
FLAG_PERSONA = "feature_persona_engine"
FLAG_MEMORY = "feature_memory_engine"
FLAG_MATCH = "feature_match_ai"
FLAG_AVATAR = "feature_avatar_agent"
FLAG_HANDSHAKE = "feature_handshake_agent"
FLAG_SAFETY = "feature_safety_meltdown"


def create_app() -> FastAPI:
    """应用工厂。每个测试独立创建实例，避免状态泄漏。"""
    settings = get_settings()
    app = FastAPI(
        title="duiyou persona-engine",
        version=__version__,
        docs_url="/docs" if not settings.is_prod else None,
        redoc_url=None,
    )

    # 注册错误处理器（硬规则#53）
    app.add_exception_handler(AppError, app_error_handler)
    app.add_exception_handler(Exception, unhandled_error_handler)

    @app.get("/health")
    async def health() -> dict[str, object]:
        """健康检查。返回服务状态+feature flag（可观测性）。"""
        return {
            "status": "ok",
            "service": SERVICE_NAME,
            "version": __version__,
            "env": settings.app_env,
            "features": {
                "persona_engine": is_enabled(FLAG_PERSONA),
                "memory_engine": is_enabled(FLAG_MEMORY),
                "match_ai": is_enabled(FLAG_MATCH),
                "avatar_agent": is_enabled(FLAG_AVATAR),
                "handshake_agent": is_enabled(FLAG_HANDSHAKE),
                "safety_meltdown": is_enabled(FLAG_SAFETY),
            },
        }

    return app
