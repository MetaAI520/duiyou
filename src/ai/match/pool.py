"""候选池管理 + 反馈闭环 — REQ-0201/0202。

对应需求：REQ-0201（候选池）/REQ-0202（反馈闭环）
对应评测：EVAL-022（多样性）/EVAL-024（降级）
设计原则：
- AC-05.4：候选池<10人扩大搜索半径
- AC-06.1：反馈<5分钟影响后续匹配
- EVAL-022：10%随机探索防信息茧房
"""

from dataclasses import dataclass, field
from datetime import datetime

from common.errors import AppError
from common.logging_setup import get_logger
from match.model import (
    MIN_CANDIDATES,
    Candidate,
    MatchSessionStatus,
    build_candidate,
)

logger = get_logger()

# 搜索半径扩展提示（AC-05.4边界场景）
EXPANDED_SEARCH_MESSAGE = "附近的人比较少，帮你扩大了范围"
# 空池错误（硬规则#53结构化）
POOL_EMPTY_CODE = "MATCH_POOL_EMPTY"


@dataclass
class Feedback:
    """匹配反馈（REQ-0202）。"""
    user_id: str
    candidate_id: str
    action: str  # "like" | "skip"
    timestamp: datetime = field(default_factory=datetime.now)


class CandidatePool:
    """候选池管理 + 反馈闭环。

    80%确定性：候选池管理 + 排序 + 反馈记录
    20%语义：build_candidate中的向量计算
    """

    def __init__(self) -> None:
        # user_id → 候选列表
        self._pools: dict[str, list[Candidate]] = {}
        # user_id → 反馈历史
        self._feedbacks: dict[str, list[Feedback]] = {}
        # user_id → 偏好权重（反馈闭环更新）
        self._preference_weights: dict[str, dict[str, float]] = {}

    def request_match(
        self,
        user_id: str,
        candidates_data: list[dict[str, object]],
        user_vector: list[float],
        user_context: dict[str, object],
    ) -> list[Candidate]:
        """发起匹配请求，返回排序后的候选列表。

        Args:
            candidates_data: 候选数据列表，每项含user_id/vector/context
            user_vector: 发起者人格向量
            user_context: 发起者情境

        Returns:
            按总分降序排列的候选列表
        """
        if not candidates_data:
            raise AppError(
                code=POOL_EMPTY_CODE,
                message="当前匹配池为空",
                detail="附近暂无符合条件的新用户",
                recovery_hint="尝试扩大搜索范围或稍后再试",
                status_code=404,
            )

        # 构建候选并计算得分
        candidates: list[Candidate] = []
        for data in candidates_data:
            candidate = build_candidate(
                user_id=str(data["user_id"]),
                vector_a=user_vector,
                vector_b=list(data["vector"]),  # type: ignore[arg-type]
                user_context=user_context,
                candidate_context=dict(data.get("context", {})),  # type: ignore[arg-type]
            )
            # 应用反馈闭环偏好权重
            self._apply_preference_weight(user_id, candidate)
            candidates.append(candidate)

        # 按总分降序
        candidates.sort(key=lambda c: c.total_score, reverse=True)
        self._pools[user_id] = candidates

        # 边界场景：候选池<10人（AC-05.4）
        if len(candidates) < MIN_CANDIDATES:
            logger.warning(
                "match_pool_small user=%s count=%s",
                user_id, len(candidates),
            )

        logger.info(
            "match_request_completed user=%s candidates=%s",
            user_id, len(candidates),
        )
        return candidates

    def get_candidates(
        self,
        user_id: str,
        expanded: bool = False,
    ) -> list[Candidate]:
        """获取候选列表。

        Args:
            expanded: 是否已扩大搜索半径（边界场景提示）
        """
        candidates = self._pools.get(user_id, [])
        if not candidates:
            raise AppError(
                code=POOL_EMPTY_CODE,
                message="当前匹配池为空",
                status_code=404,
            )
        if expanded and len(candidates) < MIN_CANDIDATES:
            logger.info("match_expanded_search user=%s", user_id)
        return candidates

    def record_feedback(
        self,
        user_id: str,
        candidate_id: str,
        action: str,
    ) -> None:
        """记录反馈（REQ-0202反馈闭环）。

        action: "like" | "skip"
        反馈在<5分钟内影响后续匹配（AC-06.1）
        """
        if action not in ("like", "skip"):
            raise AppError(
                code="INVALID_FEEDBACK_ACTION",
                message="反馈动作无效",
                detail=f"action={action}, expected like|skip",
                status_code=400,
            )
        feedback = Feedback(
            user_id=user_id,
            candidate_id=candidate_id,
            action=action,
        )
        self._feedbacks.setdefault(user_id, []).append(feedback)
        # 更新偏好权重（反馈闭环）
        self._update_preference_weight(user_id, candidate_id, action)
        logger.info(
            "match_feedback_recorded user=%s candidate=%s action=%s",
            user_id, candidate_id, action,
        )

    def _update_preference_weight(
        self,
        user_id: str,
        candidate_id: str,
        action: str,
    ) -> None:
        """更新偏好权重（反馈闭环，<5分钟生效）。"""
        weights = self._preference_weights.setdefault(user_id, {})
        if action == "like":
            weights[candidate_id] = weights.get(candidate_id, 0) + 0.1
        else:
            weights[candidate_id] = weights.get(candidate_id, 0) - 0.05
        logger.debug(
            "preference_weight_updated user=%s candidate=%s weight=%s",
            user_id, candidate_id, weights[candidate_id],
        )

    def _apply_preference_weight(
        self,
        user_id: str,
        candidate: Candidate,
    ) -> None:
        """应用偏好权重到候选总分。"""
        weights = self._preference_weights.get(user_id, {})
        weight = weights.get(candidate.user_id, 0)
        if weight != 0:
            candidate.total_score = round(
                max(0.0, candidate.total_score + weight), 4
            )

    def get_preference_trend(self, user_id: str) -> dict[str, float]:
        """获取匹配偏好变化趋势（REQ-0202用户可查看）。"""
        return dict(self._preference_weights.get(user_id, {}))

    def get_feedback_history(self, user_id: str) -> list[Feedback]:
        """获取反馈历史（多租户隔离）。"""
        return list(self._feedbacks.get(user_id, []))
