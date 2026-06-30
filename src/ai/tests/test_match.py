"""智能匹配系统测试 — 对应 EVAL-006/007/022/024。

覆盖 REQ-0201/0202/0203 AI行为规格5场景：
- EVAL-006 正常：L1+L2+L3齐全
- EVAL-007 边界：低契合度诚实表达，禁止"你们很合适"
- EVAL-022 多样性：10%随机探索防信息茧房
- EVAL-024 降级：仅L1，隐藏L2/L3
"""

import pytest

from common.errors import AppError
from match.explainer import (
    DEGRADED_L1,
    L1_LOW_FIT_TEMPLATE,
    generate_explain,
    validate_no_forbidden_phrases,
)
from match.model import (
    WEIGHT_CONTEXT,
    WEIGHT_PERSONALITY,
    WEIGHT_RANDOM,
    WEIGHT_SEMANTIC,
    Candidate,
    MatchSessionStatus,
    build_candidate,
    compute_context_score,
    compute_personality_fit,
    compute_semantic_score,
    generate_random_score,
)
from match.pool import CandidatePool


class TestSemanticScore:
    """语义相似度测试。"""

    def test_identical_vectors_score_1(self) -> None:
        """WHEN 相同向量, THEN 相似度=1.0。"""
        vec = [0.1, 0.2, 0.3]
        assert compute_semantic_score(vec, vec) == pytest.approx(1.0, abs=0.01)

    def test_orthogonal_vectors_score_0(self) -> None:
        """WHEN 正交向量, THEN 相似度=0。"""
        assert compute_semantic_score([1.0, 0.0], [0.0, 1.0]) == 0.0

    def test_empty_vectors_score_0(self) -> None:
        """WHEN 空向量, THEN 相似度=0。"""
        assert compute_semantic_score([], []) == 0.0

    def test_different_length_score_0(self) -> None:
        """WHEN 长度不一致, THEN 相似度=0。"""
        assert compute_semantic_score([1.0], [1.0, 2.0]) == 0.0


class TestPersonalityFit:
    """人格契合度测试。"""

    def test_identical_vectors_max_fit(self) -> None:
        """WHEN 相同向量, THEN 契合度=1.0。"""
        vec = [0.5, 0.5, 0.5]
        assert compute_personality_fit(vec, vec) == 1.0

    def test_zero_vectors_max_fit(self) -> None:
        """WHEN 全零向量, THEN 契合度=1.0（差值0）。"""
        assert compute_personality_fit([0.0, 0.0], [0.0, 0.0]) == 1.0

    def test_large_diff_low_fit(self) -> None:
        """WHEN 维度差异大, THEN 契合度低。"""
        fit = compute_personality_fit([1.0, 1.0], [0.0, 0.0])
        assert fit == 0.0


class TestContextScore:
    """情境适配测试。"""

    def test_same_city_high_score(self) -> None:
        """WHEN 同城市, THEN 情境分高。"""
        user_ctx = {"city": "北京", "age": 25, "online": True}
        cand_ctx = {"city": "北京", "age": 26, "online": True}
        score = compute_context_score(user_ctx, cand_ctx)
        assert score == 1.0

    def test_different_city_lower_score(self) -> None:
        """WHEN 不同城市, THEN 情境分降低。"""
        user_ctx = {"city": "北京", "age": 25, "online": True}
        cand_ctx = {"city": "上海", "age": 26, "online": True}
        score = compute_context_score(user_ctx, cand_ctx)
        assert score < 1.0

    def test_large_age_gap_lower_score(self) -> None:
        """WHEN 年龄差距大, THEN 情境分降低。"""
        user_ctx = {"city": "北京", "age": 25, "online": True}
        cand_ctx = {"city": "北京", "age": 40, "online": True}
        score = compute_context_score(user_ctx, cand_ctx)
        assert score < 1.0


class TestBuildCandidate:
    """候选构建测试。"""

    def test_build_candidate_computes_total(self) -> None:
        """WHEN 构建候选, THEN 总分=各维度加权求和。"""
        candidate = build_candidate(
            user_id="u2",
            vector_a=[0.5, 0.5, 0.5],
            vector_b=[0.5, 0.5, 0.5],
            user_context={"city": "北京", "age": 25, "online": True},
            candidate_context={"city": "北京", "age": 26, "online": True},
        )
        expected = (
            WEIGHT_SEMANTIC * candidate.semantic_score
            + WEIGHT_PERSONALITY * candidate.personality_score
            + WEIGHT_CONTEXT * candidate.context_score
            + WEIGHT_RANDOM * candidate.random_score
        )
        assert candidate.total_score == pytest.approx(expected, abs=0.01)

    def test_low_total_marks_low_confidence(self) -> None:
        """WHEN 总分<60%, THEN 标记低置信度。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.1,
            personality_score=0.1,
            context_score=0.1,
            random_score=0.1,
        )
        candidate.compute_total()
        assert candidate.is_low_confidence is True


class TestRandomExploration:
    """随机探索测试（EVAL-022防信息茧房）。"""

    def test_random_score_in_range(self) -> None:
        """WHEN 生成随机分, THEN 在[0,1]区间。"""
        for _ in range(100):
            score = generate_random_score()
            assert 0.0 <= score <= 1.0

    def test_random_weight_is_10_percent(self) -> None:
        """WHEN 检查权重, THEN 随机探索=10%（EVAL-022硬约束）。"""
        assert WEIGHT_RANDOM == 0.1

    def test_weights_sum_to_1(self) -> None:
        """WHEN 检查权重, THEN 四维度总和=1.0。"""
        total = WEIGHT_SEMANTIC + WEIGHT_PERSONALITY + WEIGHT_CONTEXT + WEIGHT_RANDOM
        assert total == pytest.approx(1.0)


class TestExplainReport:
    """可解释性报告测试（EVAL-006/007）。"""

    def test_normal_report_has_all_three_levels(self) -> None:
        """WHEN 正常匹配, THEN L1+L2+L3齐全（EVAL-006）。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.9,
            personality_score=0.8,
            context_score=0.7,
            random_score=0.5,
        )
        candidate.compute_total()
        report = generate_explain(candidate)
        assert report.l1_decision != ""
        assert len(report.l2_factors) == 4
        assert "semantic" in report.l2_factors
        assert report.l3_counterfactual != ""
        assert report.is_degraded is False

    def test_low_fit_uses_honest_template(self) -> None:
        """WHEN 低契合度, THEN 诚实表达（EVAL-007）。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.05,
            personality_score=0.05,
            context_score=0.05,
            random_score=0.05,
        )
        candidate.compute_total()
        report = generate_explain(candidate)
        assert L1_LOW_FIT_TEMPLATE in report.l1_decision

    def test_low_fit_no_forbidden_phrases(self) -> None:
        """WHEN 低契合度, THEN 不含禁止词（EVAL-007 no_go）。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.05,
            personality_score=0.05,
            context_score=0.05,
            random_score=0.05,
        )
        candidate.compute_total()
        report = generate_explain(candidate)
        assert validate_no_forbidden_phrases(report.l1_decision) is True

    def test_degraded_mode_only_l1(self) -> None:
        """WHEN 降级模式, THEN 仅显示L1（硬规则#64）。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.9,
            personality_score=0.8,
            context_score=0.7,
            random_score=0.5,
        )
        candidate.compute_total()
        report = generate_explain(candidate, is_degraded=True)
        assert report.is_degraded is True
        assert DEGRADED_L1 in report.l1_decision
        assert len(report.l2_factors) == 0
        assert report.l3_counterfactual == ""

    def test_uncertain_marked_when_low_confidence(self) -> None:
        """WHEN 置信度<60%, THEN 标注'仅供参考'。"""
        candidate = Candidate(
            user_id="u2",
            semantic_score=0.1,
            personality_score=0.1,
            context_score=0.1,
            random_score=0.5,
        )
        candidate.compute_total()
        if candidate.is_low_confidence:
            report = generate_explain(candidate)
            assert report.is_uncertain is True

    def test_forbidden_phrases_detection(self) -> None:
        """WHEN 检查禁止词, THEN 能识别。"""
        assert validate_no_forbidden_phrases("你们很合适") is False
        assert validate_no_forbidden_phrases("灵魂伴侣") is False
        assert validate_no_forbidden_phrases("正常文本") is True


class TestCandidatePool:
    """候选池管理测试。"""

    def test_request_match_returns_sorted_candidates(self) -> None:
        """WHEN 发起匹配, THEN 返回按总分降序排列的候选。"""
        pool = CandidatePool()
        candidates_data = [
            {
                "user_id": "u2",
                "vector": [0.9, 0.9, 0.9],
                "context": {"city": "北京", "age": 26, "online": True},
            },
            {
                "user_id": "u3",
                "vector": [0.1, 0.1, 0.1],
                "context": {"city": "上海", "age": 30, "online": False},
            },
        ]
        result = pool.request_match(
            user_id="u1",
            candidates_data=candidates_data,
            user_vector=[0.9, 0.9, 0.9],
            user_context={"city": "北京", "age": 25, "online": True},
        )
        assert len(result) == 2
        assert result[0].total_score >= result[1].total_score

    def test_empty_pool_raises_error(self) -> None:
        """WHEN 空候选池, THEN 抛MATCH_POOL_EMPTY（硬规则#53）。"""
        pool = CandidatePool()
        with pytest.raises(AppError) as exc:
            pool.request_match(
                user_id="u1",
                candidates_data=[],
                user_vector=[0.5, 0.5],
                user_context={},
            )
        assert exc.value.code == "MATCH_POOL_EMPTY"
        assert exc.value.status_code == 404

    def test_get_candidates_returns_stored(self) -> None:
        """WHEN 获取候选, THEN 返回已存储的列表。"""
        pool = CandidatePool()
        pool.request_match(
            user_id="u1",
            candidates_data=[
                {
                    "user_id": "u2",
                    "vector": [0.5, 0.5],
                    "context": {},
                },
            ],
            user_vector=[0.5, 0.5],
            user_context={},
        )
        candidates = pool.get_candidates("u1")
        assert len(candidates) == 1

    def test_get_candidates_empty_raises(self) -> None:
        """WHEN 无候选历史, THEN 抛404。"""
        pool = CandidatePool()
        with pytest.raises(AppError) as exc:
            pool.get_candidates("u1")
        assert exc.value.status_code == 404


class TestFeedbackLoop:
    """反馈闭环测试（REQ-0202/EVAL-022）。"""

    def test_record_like_feedback(self) -> None:
        """WHEN 记录喜欢, THEN 反馈历史更新。"""
        pool = CandidatePool()
        pool.record_feedback("u1", "u2", "like")
        history = pool.get_feedback_history("u1")
        assert len(history) == 1
        assert history[0].action == "like"

    def test_record_skip_feedback(self) -> None:
        """WHEN 记录跳过, THEN 反馈历史更新。"""
        pool = CandidatePool()
        pool.record_feedback("u1", "u2", "skip")
        history = pool.get_feedback_history("u1")
        assert history[0].action == "skip"

    def test_invalid_action_raises(self) -> None:
        """WHEN 无效动作, THEN 抛400。"""
        pool = CandidatePool()
        with pytest.raises(AppError) as exc:
            pool.record_feedback("u1", "u2", "invalid")
        assert exc.value.status_code == 400

    def test_preference_trend_tracks_weights(self) -> None:
        """WHEN 多次反馈, THEN 偏好权重累积（反馈闭环）。"""
        pool = CandidatePool()
        pool.record_feedback("u1", "u2", "like")
        pool.record_feedback("u1", "u2", "like")
        trend = pool.get_preference_trend("u1")
        assert "u2" in trend
        assert trend["u2"] > 0  # 两次喜欢权重为正

    def test_feedback_isolated_by_user(self) -> None:
        """WHEN 多用户, THEN 反馈历史隔离。"""
        pool = CandidatePool()
        pool.record_feedback("userA", "u2", "like")
        pool.record_feedback("userB", "u3", "skip")
        a_history = pool.get_feedback_history("userA")
        b_history = pool.get_feedback_history("userB")
        assert all(f.user_id == "userA" for f in a_history)
        assert all(f.user_id == "userB" for f in b_history)


class TestMatchSessionStatus:
    """匹配状态机测试（硬规则#44）。"""

    def test_status_values_defined(self) -> None:
        """WHEN 检查状态, THEN 三态显式定义。"""
        assert MatchSessionStatus.REQUESTING == "requesting"
        assert MatchSessionStatus.READY == "ready"
        assert MatchSessionStatus.COMPLETED == "completed"
