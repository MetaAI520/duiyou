"""duiyou AI中台共享模块。

提供配置、错误、Feature Flag、日志等基础能力。
所有Agent服务共享此模块，避免重复实现。
"""

__all__ = ["config", "errors", "feature_flags", "logging_setup"]
