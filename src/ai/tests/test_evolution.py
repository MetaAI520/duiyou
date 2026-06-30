"""动态演化引擎测试 — 对应 EVAL-005 + REQ-0103。

覆盖场景：
- 正常：反馈信号触发演化
- 边界：空反馈/极端信号
- 回滚：多版本回滚
- 审计：事件记录完整性
"""

import pytest

from persona_engine.persona_vector.evolution import (
    EvolutionEngine,
    EvolutionTrigger,
)
from persona_engine.persona_vector.model import PersonaVector, VectorVersion


class TestEvolutionEngine:
    """演化引擎测试（EVAL-005）。"""

    def _create_base_vector(self) -> PersonaVector:
        """创建基础向量。"""
        pv = PersonaVector(user_id="u1", version=VectorVersion.V1)
        pv.set_dimension("hobby", [0.5] * 25)
        pv.set_dimension("lifestyle", [0.3] * 25)
        return pv

    def test_evolve_creates_v2_version(self) -> None:
        """WHEN 演化, THEN 版本升级为v2。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        new_pv = engine.evolve(pv, {"hobby": 0.5})
        assert new_pv.version == VectorVersion.V2
        assert new_pv.user_id == "u1"

    def test_evolve_adjusts_dimension_values(self) -> None:
        """WHEN 正反馈信号, THEN 维度值增强。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        old_hobby = pv.get_dimension("hobby")[0]
        new_pv = engine.evolve(pv, {"hobby": 1.0})
        new_hobby = new_pv.get_dimension("hobby")[0]
        assert new_hobby > old_hobby  # 增强
        # 调整幅度=信号×学习率=1.0×0.05=0.05
        assert new_hobby == pytest.approx(old_hobby + 0.05, abs=0.01)

    def test_evolve_negative_signal_weakens(self) -> None:
        """WHEN 负反馈信号, THEN 维度值弱化。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        old_hobby = pv.get_dimension("hobby")[0]
        new_pv = engine.evolve(pv, {"hobby": -1.0})
        new_hobby = new_pv.get_dimension("hobby")[0]
        assert new_hobby < old_hobby  # 弱化

    def test_evolve_unknown_dimension_ignored(self) -> None:
        """WHEN 未知维度反馈, THEN 忽略不报错。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        new_pv = engine.evolve(pv, {"unknown_dim": 0.5})
        assert new_pv.version == VectorVersion.V2

    def test_evolve_records_audit_event(self) -> None:
        """WHEN 演化, THEN 记录可审计事件（硬规则#16）。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        engine.evolve(pv, {"hobby": 0.5}, trigger=EvolutionTrigger.FEEDBACK)
        history = engine.get_history("u1")
        assert len(history.events) == 1
        event = history.events[0]
        assert event.trigger == EvolutionTrigger.FEEDBACK
        assert event.dimension_affected == "hobby"
        assert event.user_id == "u1"

    def test_rollback_returns_previous_version(self) -> None:
        """WHEN 回滚, THEN 返回上一版本（硬规则#60）。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        engine.evolve(pv, {"hobby": 0.5})
        rolled = engine.rollback("u1", steps=1)
        assert rolled is not None
        assert rolled.version == VectorVersion.ROLLBACK

    def test_rollback_no_history_returns_none(self) -> None:
        """WHEN 无历史回滚, THEN 返回None。"""
        engine = EvolutionEngine()
        result = engine.rollback("u1")
        assert result is None

    def test_multiple_evolutions_then_rollback(self) -> None:
        """WHEN 多次演化后回滚, THEN 回到指定版本。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        v2 = engine.evolve(pv, {"hobby": 0.5})
        engine.evolve(v2, {"lifestyle": -0.3})
        # 回滚2步回到v1
        rolled = engine.rollback("u1", steps=2)
        assert rolled is not None
        # v1的hobby应该是原始值0.5
        assert rolled.get_dimension("hobby")[0] == pytest.approx(0.5, abs=0.01)

    def test_evolve_preserves_other_dimensions(self) -> None:
        """WHEN 演化hobby, THEN lifestyle保持不变。"""
        engine = EvolutionEngine()
        pv = self._create_base_vector()
        old_lifestyle = pv.get_dimension("lifestyle").copy()
        new_pv = engine.evolve(pv, {"hobby": 0.5})
        assert new_pv.get_dimension("lifestyle") == old_lifestyle

    def test_evolve_clamps_to_range(self) -> None:
        """WHEN 调整后超出[-1,1], THEN 截断到边界。"""
        engine = EvolutionEngine()
        pv = PersonaVector(user_id="u1")
        pv.set_dimension("hobby", [0.99] * 25)  # 接近上限
        new_pv = engine.evolve(pv, {"hobby": 1.0})  # 正反馈
        new_hobby = new_pv.get_dimension("hobby")[0]
        assert new_hobby <= 1.0  # 不超过上限
