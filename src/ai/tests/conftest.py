"""pytest 全局fixture — 队友（duiyou）AI中台。

策略（unit-criteria.md §3.3）：
- 所有LLM调用必须Mock，禁止调用真实API
- 所有外部服务（Milvus/Postgres/Redis）必须Mock
- 每个测试必须独立，不依赖执行顺序
"""

import os
from collections.abc import Iterator
from unittest.mock import MagicMock

import pytest
from pytest_mock import MockerFixture

# 测试环境变量（在任何import之前设置）
os.environ.setdefault("APP_ENV", "dev")
os.environ.setdefault("FEATURE_PERSONA_ENGINE", "true")
os.environ.setdefault("FEATURE_SAFETY_MELTDOWN", "true")
os.environ.setdefault("DEEPSEEK_API_KEY", "test-key-not-real")


@pytest.fixture
def env_dev(monkeypatch: pytest.MonkeyPatch) -> Iterator[None]:
    """强制dev环境。"""
    monkeypatch.setenv("APP_ENV", "dev")
    yield


@pytest.fixture
def mock_llm_response(mocker: pytest.MonkeyPatch) -> Iterator[MagicMock]:
    """Mock LLM调用，所有测试默认使用此fixture。

    使用：
        def test_xxx(mock_llm_response):
            mock_llm_response.return_value = {"content": "..."}
    """
    mock = mocker.patch("common.llm_client.chat_completion")
    mock.return_value = {"content": "mock response", "tokens": 100}
    yield mock


@pytest.fixture
def mock_milvus(mocker: MockerFixture) -> Iterator[MagicMock]:
    """Mock Milvus向量数据库。"""
    mock = mocker.patch("common.milvus_client.get_collection")
    mock.return_value = mocker.MagicMock()
    yield mock

