"""结构化日志 + OTel GenAI接入点 — 硬规则#28 / P15。

所有LLM调用必须接入OTel GenAI Semantic Conventions。
本模块提供统一日志器与trace span入口。
"""

import logging
import sys

from .config import get_settings

_logger: logging.Logger | None = None


def get_logger(name: str = "duiyou-ai") -> logging.Logger:
    """获取统一日志器。单例，避免重复配置Handler。"""
    global _logger
    if _logger is not None:
        return _logger

    settings = get_settings()
    logger = logging.getLogger(name)
    logger.setLevel(settings.log_level)

    # 避免重复添加handler
    if not logger.handlers:
        handler = logging.StreamHandler(sys.stdout)
        fmt = logging.Formatter(
            '{"ts":"%(asctime)s","level":"%(levelname)s",'
            '"logger":"%(name)s","msg":"%(message)s"}'
        )
        handler.setFormatter(fmt)
        logger.addHandler(handler)

    logger.propagate = False
    _logger = logger
    return logger
