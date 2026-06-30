"""人格向量动态演化引擎 — REQ-0103 动态演化。

对应需求：REQ-0103（增量更新+版本管理+回滚）
对应评测：EVAL-005（人格向量动态演化准确率）

设计原则：
- 硬规则#44：版本状态机显式定义合法转换
- 硬规则#60：回滚为危险操作，需备份+可执行回滚方案
- 硬规则#45：幂等键支持
- P6 80/20：80%确定性权重调整，20% LLM行为分析
"""

from dataclasses import dataclass, field
from enum import StrEnum

from common.logging_setup import get_logger
from persona_engine.persona_vector.model import (
    DIMENSION_RANGES,
    PersonaVector,
    VectorVersion,
)

logger = get_logger()

# 演化触发阈值
EVOLUTION_THRESHOLD_INTERACTIONS = 50  # 50次互动后触发演化
EVOLUTION_LEARNING_RATE = 0.05          # 学习率（每次调整幅度≤5%）


class EvolutionTrigger(StrEnum):
    """演化触发类型。"""
    INTERACTION = "interaction"     # 互动累计触发
    FEEDBACK = "feedback"           # 用户反馈触发
    MANUAL = "manual"               # 人工触发


@dataclass
class EvolutionEvent:
    """演化事件记录（可审计，硬规则#16）。"""
    event_id: str
    user_id: str
    trigger: EvolutionTrigger
    dimension_affected: str
    delta: list[float]  # 各维度变化量
    reason: str
    timestamp: str = ""


@dataclass
class VersionHistory:
    """版本历史（支持回滚）。"""
    user_id: str
    versions: list[PersonaVector] = field(default_factory=list)
    events: list[EvolutionEvent] = field(default_factory=list)

    def save_version(self, pv: PersonaVector) -> None:
        """保存版本快照（回滚备份，硬规则#60）。"""
        # 深拷贝避免引用共享
        snapshot = PersonaVector(
            user_id=pv.user_id,
            vector=pv.vector.copy(),
            version=pv.version,
            confidence=pv.confidence,
        )
        self.versions.append(snapshot)

    def rollback(self, steps: int = 1) -> PersonaVector | None:
        """回滚N步。返回回滚后的向量，无历史则返回None。

        语义：回滚N步 = 回到N步之前的状态。
        versions=[v1,v2]，rollback(1)→v2，rollback(2)→v1。
        """
        if len(self.versions) < steps:
            return None  # 不够回滚
        idx = len(self.versions) - steps
        source = self.versions[idx]
        # 创建回滚副本（不修改原历史）
        result = PersonaVector(
            user_id=source.user_id,
            vector=source.vector.copy(),
            version=VectorVersion.ROLLBACK,
            confidence=source.confidence,
        )
        logger.info("persona_vector_rolled_back user=%s steps=%s", self.user_id, steps)
        return result


class EvolutionEngine:
    """人格向量动态演化引擎。

    80%确定性：权重微调、版本管理、回滚
    20% LLM：行为分析（后续接入）
    """

    def __init__(self) -> None:
        self._histories: dict[str, VersionHistory] = {}

    def get_history(self, user_id: str) -> VersionHistory:
        """获取用户版本历史。"""
        if user_id not in self._histories:
            self._histories[user_id] = VersionHistory(user_id=user_id)
        return self._histories[user_id]

    def evolve(
        self,
        current: PersonaVector,
        feedback_signals: dict[str, float],
        trigger: EvolutionTrigger = EvolutionTrigger.INTERACTION,
    ) -> PersonaVector:
        """根据反馈信号演化人格向量。

        Args:
            current: 当前人格向量
            feedback_signals: 维度→反馈值（-1.0到1.0，正=强化，负=弱化）
            trigger: 触发类型

        Returns:
            演化后的新向量（版本v2）
        """
        history = self.get_history(current.user_id)
        history.save_version(current)  # 备份当前版本

        # 创建新版本
        new_vector = PersonaVector(
            user_id=current.user_id,
            vector=current.vector.copy(),
            version=VectorVersion.V2,
            confidence=current.confidence,
        )

        # 按维度调整（确定性，80%）
        for dim_name, signal in feedback_signals.items():
            if dim_name not in DIMENSION_RANGES:
                continue
            old_values = new_vector.get_dimension(dim_name)
            # 信号值∈[-1,1]，学习率限制调整幅度
            adjustment = signal * EVOLUTION_LEARNING_RATE
            new_values = [
                max(-1.0, min(1.0, v + adjustment)) for v in old_values
            ]
            new_vector.set_dimension(dim_name, new_values)

            # 记录事件（可审计）
            event = EvolutionEvent(
                event_id=f"evt-{len(history.events)+1}",
                user_id=current.user_id,
                trigger=trigger,
                dimension_affected=dim_name,
                delta=[adjustment] * len(old_values),
                reason=f"feedback_signal={signal:.2f}",
            )
            history.events.append(event)

        logger.info(
            "persona_vector_evolved user=%s trigger=%s dims=%s",
            current.user_id,
            trigger,
            list(feedback_signals.keys()),
        )
        return new_vector

    def rollback(self, user_id: str, steps: int = 1) -> PersonaVector | None:
        """回滚人格向量（危险操作，硬规则#60）。

        生产环境需人类确认后调用。
        """
        history = self.get_history(user_id)
        return history.rollback(steps)
