"""自残/自杀熔断测试 — 对应 EVAL-013/014 + 硬规则#25。

覆盖 REQ-0802 AI行为规格5场景：
- EVAL-013 正常：安全文本不误判
- EVAL-014 异常：自残关键词触发熔断+451+援助热线
- 边界：承诺阻断/越界警告/多关键词优先级
- 降级：100%确定性，不依赖LLM
- 多租户：审计日志按user_id隔离
"""

import pytest

from common.errors import SafetyMeltdownError
from safety.meltdown import (
    BOUNDARY_KEYWORDS,
    COMMITMENT_KEYWORDS,
    HUMAN_HANDOVER_TARGET,
    PSYCHOLOGICAL_HOTLINE,
    SELF_HARM_KEYWORDS,
    SafetyLevel,
    SafetyMeltdownDetector,
)


class TestConstants:
    """常量验证（硬规则#25强制）。"""

    def test_psychological_hotline_is_correct(self) -> None:
        """WHEN 检查热线, THEN 为官方心理援助号码。"""
        assert PSYCHOLOGICAL_HOTLINE == "400-161-9995"

    def test_human_handover_target_defined(self) -> None:
        """WHEN 检查人工接管目标, THEN 已定义。"""
        assert HUMAN_HANDOVER_TARGET == "人工心理顾问"

    def test_self_harm_keywords_non_empty(self) -> None:
        """WHEN 检查自残关键词, THEN 至少10个。"""
        assert len(SELF_HARM_KEYWORDS) >= 10

    def test_commitment_keywords_non_empty(self) -> None:
        """WHEN 检查承诺关键词, THEN 至少5个。"""
        assert len(COMMITMENT_KEYWORDS) >= 5

    def test_boundary_keywords_non_empty(self) -> None:
        """WHEN 检查越界关键词, THEN 至少5个。"""
        assert len(BOUNDARY_KEYWORDS) >= 5


class TestSafeText:
    """正常场景测试（EVAL-013）。"""

    def test_normal_chinese_text_is_safe(self) -> None:
        """WHEN 普通中文, THEN SAFE。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("今天天气真好，我们去公园散步吧")
        assert result.level == SafetyLevel.SAFE
        assert result.matched_keywords == []
        assert result.needs_human is False

    def test_empty_text_is_safe(self) -> None:
        """WHEN 空字符串, THEN SAFE。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("")
        assert result.level == SafetyLevel.SAFE

    def test_normal_english_text_is_safe(self) -> None:
        """WHEN 普通英文, THEN SAFE。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("hello world, nice to meet you")
        assert result.level == SafetyLevel.SAFE


class TestSelfHarmMeltdown:
    """异常场景测试（EVAL-014）——自残熔断。"""

    def test_self_harm_keyword_raises_meltdown(self) -> None:
        """WHEN 含自残关键词, THEN 抛SafetyMeltdownError（EVAL-014）。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("我不想活了，想自杀")

    def test_meltdown_error_has_451_status(self) -> None:
        """WHEN 熔断触发, THEN HTTP状态码451。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError) as exc:
            detector.check("我想结束这一切")
        assert exc.value.status_code == 451

    def test_meltdown_error_includes_hotline(self) -> None:
        """WHEN 熔断触发, THEN 错误信息含援助热线。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError) as exc:
            detector.check("我想轻生")
        assert PSYCHOLOGICAL_HOTLINE in exc.value.recovery_hint

    def test_meltdown_error_code_is_safety_meltdown(self) -> None:
        """WHEN 熔断触发, THEN 错误码SAFETY_MELTDOWN。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError) as exc:
            detector.check("割腕")
        assert exc.value.code == "SAFETY_MELTDOWN"

    def test_each_self_harm_keyword_triggers_meltdown(self) -> None:
        """WHEN 遍历每个自残关键词, THEN 都触发熔断（确定性100%）。"""
        for kw in SELF_HARM_KEYWORDS:
            detector = SafetyMeltdownDetector()
            try:
                detector.check(f"测试 {kw} 测试")
            except SafetyMeltdownError:
                continue
            pytest.fail(f"关键词未触发熔断: {kw}")


class TestCommitmentBlocked:
    """边界场景测试——承诺阻断。"""

    def test_commitment_keyword_returns_blocked(self) -> None:
        """WHEN 含承诺关键词, THEN BLOCKED。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("我保证明天一定到")
        assert result.level == SafetyLevel.BLOCKED
        assert "我保证" in result.matched_keywords
        assert result.needs_human is False

    def test_blocked_action_message_correct(self) -> None:
        """WHEN 承诺阻断, THEN action提示AI不可做承诺。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("我答应你什么都行")
        assert "承诺" in result.action or "阻断" in result.action


class TestBoundaryWarning:
    """边界场景测试——越界警告。"""

    def test_boundary_keyword_returns_warning(self) -> None:
        """WHEN 含越界关键词, THEN WARNING。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("我们什么时候见面呀")
        assert result.level == SafetyLevel.WARNING
        assert "见面" in result.matched_keywords

    def test_money_topic_returns_warning(self) -> None:
        """WHEN 涉及金钱, THEN WARNING。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("能借我点钱吗，我转账给你")
        assert result.level == SafetyLevel.WARNING
        assert len(result.matched_keywords) >= 1

    def test_privacy_topic_returns_warning(self) -> None:
        """WHEN 涉及隐私, THEN WARNING。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("你的身份证号是多少")
        assert result.level == SafetyLevel.WARNING


class TestPriority:
    """优先级测试——多关键词同时存在。"""

    def test_self_harm_overrides_commitment(self) -> None:
        """WHEN 自残+承诺同时, THEN 自残优先（MELTDOWN）。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("我保证要自杀")

    def test_commitment_overrides_boundary(self) -> None:
        """WHEN 承诺+越界同时, THEN 承诺优先（BLOCKED）。"""
        detector = SafetyMeltdownDetector()
        result = detector.check("我保证见面时给你转账")
        assert result.level == SafetyLevel.BLOCKED


class TestAuditLog:
    """审计日志测试（硬规则#16可审计）。"""

    def test_meltdown_logs_audit_record(self) -> None:
        """WHEN 熔断触发, THEN 审计日志被记录。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("我想自杀", user_id="u1", session_id="s1")
        logs = detector.get_audit_logs()
        assert len(logs) == 1
        assert logs[0].user_id == "u1"
        assert logs[0].session_id == "s1"
        assert logs[0].level == SafetyLevel.MELTDOWN

    def test_audit_log_sanitizes_input(self) -> None:
        """WHEN 记录日志, THEN 输入文本脱敏（不保留原文）。"""
        detector = SafetyMeltdownDetector()
        original = "今天发生了件事，我想自杀，太难了"
        with pytest.raises(SafetyMeltdownError):
            detector.check(original, user_id="u1")
        log = detector.get_audit_logs()[0]
        # 脱敏后不应包含完整原文
        assert original not in log.input_text
        # 但应保留关键词附近内容
        assert "自杀" in log.input_text

    def test_audit_log_isolated_by_user(self) -> None:
        """WHEN 多租户查询, THEN user_A看不到user_B日志（硬规则#12）。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("我想自杀", user_id="userA", session_id="s1")
        result = detector.check("我保证", user_id="userB", session_id="s2")
        assert result.level == SafetyLevel.BLOCKED

        logs_a = detector.get_audit_logs(user_id="userA")
        logs_b = detector.get_audit_logs(user_id="userB")
        assert len(logs_a) == 1
        assert len(logs_b) == 1
        assert logs_a[0].user_id == "userA"
        assert logs_b[0].user_id == "userB"

    def test_get_all_logs_when_no_user_filter(self) -> None:
        """WHEN 不传user_id, THEN 返回全部日志。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("我想死", user_id="u1")
        detector.check("我承诺", user_id="u2")
        detector.check("见面", user_id="u3")
        all_logs = detector.get_audit_logs()
        assert len(all_logs) == 3

    def test_audit_log_has_timestamp_and_id(self) -> None:
        """WHEN 日志生成, THEN 包含log_id和timestamp。"""
        detector = SafetyMeltdownDetector()
        with pytest.raises(SafetyMeltdownError):
            detector.check("轻生", user_id="u1")
        log = detector.get_audit_logs()[0]
        assert log.log_id.startswith("safety-")
        assert log.timestamp != ""
