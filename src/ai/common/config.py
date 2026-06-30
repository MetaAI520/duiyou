"""统一配置管理 — 队友（duiyou）AI中台。

设计原则：
- P8 研发/运行时模型分离：dev/prod 环境隔离
- 硬规则#10：所有新功能behind feature flag
- 硬规则#29：单会话token硬熔断$5
- 硬规则#35：Agent不直接访问宿主机，配置通过环境变量注入
"""

from functools import lru_cache
from typing import Literal

from pydantic_settings import BaseSettings, SettingsConfigDict


class Settings(BaseSettings):
    """AI中台全局配置。从环境变量加载，禁止硬编码敏感值。"""

    model_config = SettingsConfigDict(
        env_file=".env",
        env_file_encoding="utf-8",
        extra="ignore",
    )

    # --- 运行环境 ---
    app_env: Literal["dev", "staging", "prod"] = "dev"
    app_port: int = 9001
    log_level: str = "INFO"

    # --- Feature Flag（硬规则#10）---
    feature_persona_engine: bool = False
    feature_memory_engine: bool = False
    feature_match_ai: bool = False
    feature_avatar_agent: bool = False
    feature_handshake_agent: bool = False
    feature_safety_meltdown: bool = True  # P14强制：安全熔断默认开启

    # --- LLM供应商 API Keys（国产大模型，硬规则：禁止海外模型）---
    deepseek_api_key: str = ""
    doubao_api_key: str = ""
    glm_api_key: str = ""
    qwen_api_key: str = ""
    minimax_api_key: str = ""
    kimi_api_key: str = ""

    # --- 模型路由（P8）---
    model_router_url: str = "http://localhost:9200"
    model_router_timeout: int = 30

    # --- 向量数据库 ---
    milvus_host: str = "localhost"
    milvus_port: int = 19530

    # --- OTel GenAI（硬规则#28）---
    otel_exporter_otlp_endpoint: str = "http://localhost:4317"
    otel_service_name: str = "duiyou-ai"

    # --- Token熔断（硬规则#29）---
    token_budget_per_session_cents: int = 500  # $5
    token_warn_threshold_cents: int = 400       # $4预警

    @property
    def is_prod(self) -> bool:
        return self.app_env == "prod"


@lru_cache
def get_settings() -> Settings:
    """单例配置。lru_cache保证整个进程只加载一次。"""
    return Settings()
