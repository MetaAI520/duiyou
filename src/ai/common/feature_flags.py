"""Feature Flag 网关 — 硬规则#10。

所有新功能必须behind feature flag。
Feature Flag检查在确定性层执行，AI不参与判断（硬规则#46）。
"""

from fastapi import HTTPException

from .config import get_settings


def is_enabled(flag_name: str) -> bool:
    """查询feature flag状态。

    Args:
        flag_name: 配置项名（如 "feature_persona_engine"）

    Returns:
        bool: 是否启用
    """
    settings = get_settings()
    return bool(getattr(settings, flag_name, False))


def require_feature(flag_name: str) -> None:
    """断言feature已开启，否则返回403。

    用于API入口守卫，未开启的功能直接拒绝。
    """
    if not is_enabled(flag_name):
        raise HTTPException(
            status_code=403,
            detail={
                "code": "FEATURE_DISABLED",
                "message": "该功能暂未开放",
                "recovery_hint": "请联系管理员或在配置中开启",
            },
        )
