"""AI握手测试 — 对应 EVAL-012。

覆盖 REQ-0401/0402/0403 AI行为规格5场景：
- 正常：握手完成，话题TOP3+画像+破冰话术
- 边界：兴趣交集<2→补充通用话题；未同意→画像为空
- 异常：契合度<60%→标注低置信度
- 降级：无画像数据→基础信息
- 不确定：低契合度→破冰话术标注"试试看"
"""

import pytest

from handshake.agent import (
    FORBIDDEN_PORTRAIT_PHRASES,
    GENERIC_TOPICS,
    PORTRAIT_MAX_CHARS,
    PORTRAIT_MIN_CHARS,
    CommonTopic,
    HandshakeAgent,
    HandshakeResult,
    HandshakeStatus,
    validate_portrait,
)


class TestHandshakeNormal:
    """正常场景测试。"""

    def test_shake_returns_completed_result(self) -> None:
        """WHEN 执行握手, THEN 状态COMPLETED。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5, 0.5, 0.5],
            vector_b=[0.6, 0.6, 0.6],
            interests_a=["电影", "吉他", "露营"],
            interests_b=["电影", "吉他", "摄影"],
            profile_a={"interests": "电影和吉他", "style": "喜欢周末窝沙发看老电影"},
            profile_b={"interests": "电影和摄影", "style": "喜欢户外摄影"},
        )
        assert result.status == HandshakeStatus.COMPLETED
        assert result.fit_score > 0

    def test_shake_generates_common_topics(self) -> None:
        """WHEN 兴趣有交集, THEN 生成共同话题。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影", "吉他"],
            interests_b=["电影", "吉他"],
            profile_a={},
            profile_b={},
        )
        assert len(result.common_topics) == 3  # TOP3
        # 交集话题在前
        assert any(t.title == "电影" for t in result.common_topics)

    def test_shake_generates_portrait(self) -> None:
        """WHEN 双方同意, THEN 生成画像。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影"],
            interests_b=["电影"],
            profile_a={"interests": "电影", "style": "喜欢看老电影"},
            profile_b={"interests": "电影", "style": "喜欢摄影"},
        )
        assert result.portrait_a != ""
        assert result.portrait_b != ""

    def test_shake_generates_icebreaker_hint(self) -> None:
        """WHEN 握手完成, THEN 包含破冰话术。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.9],
            vector_b=[0.9],
            interests_a=["电影"],
            interests_b=["电影"],
            profile_a={},
            profile_b={},
        )
        assert result.icebreaker_hint != ""


class TestHandshakeBoundary:
    """边界场景测试。"""

    def test_low_interest_intersection_adds_generic_topics(self) -> None:
        """WHEN 兴趣交集<3, THEN 补充通用话题。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影"],
            interests_b=["音乐"],  # 无交集
            profile_a={},
            profile_b={},
        )
        assert len(result.common_topics) == 3
        # 应包含通用话题
        generic = [t for t in result.common_topics if t.is_generic]
        assert len(generic) >= 2

    def test_no_consent_no_portrait(self) -> None:
        """WHEN 未同意展示画像, THEN 画像为空（REQ-0402）。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影"],
            interests_b=["电影"],
            profile_a={"interests": "电影", "style": "喜欢看电影"},
            profile_b={"interests": "电影", "style": "喜欢看电影"},
            consent_a=False,
            consent_b=False,
        )
        assert result.portrait_a == ""
        assert result.portrait_b == ""

    def test_low_fit_marks_low_confidence(self) -> None:
        """WHEN 契合度<60%, THEN 标注低置信度。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[1.0, 0.0, 0.0],  # 正交向量
            vector_b=[0.0, 0.0, 1.0],
            interests_a=["电影"],
            interests_b=["音乐"],
            profile_a={},
            profile_b={},
        )
        assert result.is_low_confidence is True
        assert "试试看" in result.icebreaker_hint


class TestPortraitValidation:
    """画像卡片验证测试（EVAL-012）。"""

    def test_portrait_length_in_range(self) -> None:
        """WHEN 生成画像, THEN 50-100字（AC-13.2）。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影"],
            interests_b=["电影"],
            profile_a={"interests": "电影和吉他", "style": "喜欢周末窝沙发看老电影，对诺兰有自己见解"},
            profile_b={},
        )
        if result.portrait_a:
            assert PORTRAIT_MIN_CHARS <= len(result.portrait_a) <= PORTRAIT_MAX_CHARS

    def test_portrait_no_forbidden_phrases(self) -> None:
        """WHEN 生成画像, THEN 不含禁止词（EVAL-012 no_go）。"""
        agent = HandshakeAgent()
        result = agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=["电影"],
            interests_b=["电影"],
            profile_a={"interests": "电影", "style": "喜欢看电影"},
            profile_b={},
        )
        assert validate_portrait(result.portrait_a) is True

    def test_validate_portrait_detects_forbidden(self) -> None:
        """WHEN 检查禁止词, THEN 能识别。"""
        assert validate_portrait("超级可爱超级有趣") is False
        assert validate_portrait("你一定会喜欢她") is False
        assert validate_portrait("正常画像文本") is True


class TestHandshakeStatus:
    """握手状态机测试（硬规则#44）。"""

    def test_status_values_defined(self) -> None:
        """WHEN 检查状态, THEN 三态显式定义。"""
        assert HandshakeStatus.PENDING == "pending"
        assert HandshakeStatus.COMPLETED == "completed"
        assert HandshakeStatus.FAILED == "failed"

    def test_get_result_returns_stored(self) -> None:
        """WHEN 查询结果, THEN 返回已存储的握手结果。"""
        agent = HandshakeAgent()
        agent.shake(
            handshake_id="h1",
            user_a_id="u1",
            user_b_id="u2",
            vector_a=[0.5],
            vector_b=[0.5],
            interests_a=[],
            interests_b=[],
            profile_a={},
            profile_b={},
        )
        result = agent.get_result("h1")
        assert result is not None
        assert result.handshake_id == "h1"

    def test_get_nonexistent_returns_none(self) -> None:
        """WHEN 查询不存在握手, THEN 返回None。"""
        agent = HandshakeAgent()
        assert agent.get_result("nonexistent") is None
