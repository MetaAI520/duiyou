"""健康检查测试 — TDD第一步（硬规则#7 EDD原则）。

对应验收：
- AC-infrastructure.1: AI中台服务可启动
- AC-infrastructure.2: 健康检查端点返回200
- 硬规则#10: 未开启feature flag的端点返回403
"""

from fastapi.testclient import TestClient

from persona_engine.main import create_app


class TestHealthEndpoint:
    """健康检查端点测试。"""

    def test_health_returns_200(self) -> None:
        """WHEN 访问 /health, THEN 返回200+status=ok。"""
        app = create_app()
        with TestClient(app) as client:
            resp = client.get("/health")
        assert resp.status_code == 200
        body = resp.json()
        assert body["status"] == "ok"
        assert "service" in body
        assert "version" in body

    def test_health_includes_feature_flags(self) -> None:
        """WHEN 访问 /health, THEN 返回当前feature flag状态（可观测性）。"""
        app = create_app()
        with TestClient(app) as client:
            resp = client.get("/health")
        body = resp.json()
        assert "features" in body
        assert isinstance(body["features"], dict)
        # 安全熔断默认开启（P14强制）
        assert body["features"]["safety_meltdown"] is True

    def test_root_redirects_to_docs(self) -> None:
        """WHEN 访问 /, THEN 重定向到 /docs（开发态）或404（生产态）。"""
        app = create_app()
        with TestClient(app) as client:
            resp = client.get("/", follow_redirects=False)
        # dev环境允许docs，prod环境应禁用
        assert resp.status_code in (307, 302, 404)
