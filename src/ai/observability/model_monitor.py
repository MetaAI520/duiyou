"""模型输出分布监控 — P15模型静默更新检测。

通过监控模型输出分布变化（KL散度）检测模型是否被静默更新。
当KL散度超过阈值，触发告警（可能模型版本变化导致输出行为漂移）。

设计原则：
- 80/20：100%确定性统计计算
- P15：模型静默更新检测
- 硬规则#28：所有LLM调用接入OTel GenAI
"""

import math
from collections import Counter
from dataclasses import dataclass, field

from common.logging_setup import get_logger

logger = get_logger()

# KL散度告警阈值（经验值：>0.1表示分布显著变化）
KL_DIVERGENCE_ALERT_THRESHOLD = 0.1

# 最小样本数（样本太少不计算KL散度）
MIN_SAMPLES_FOR_KL = 30


@dataclass
class OutputDistribution:
    """模型输出分布。"""
    finish_reasons: Counter = field(default_factory=Counter)  # 结束原因分布
    length_buckets: Counter = field(default_factory=Counter)  # 长度分桶分布
    error_rate: float = 0.0
    total_samples: int = 0

    def add_sample(self, finish_reason: str, output_length: int, is_error: bool) -> None:
        """添加一个样本。"""
        self.finish_reasons[finish_reason] += 1
        # 长度分桶：<50/50-200/200-500/>500
        bucket = self._length_bucket(output_length)
        self.length_buckets[bucket] += 1
        self.total_samples += 1
        # 错误率（滑动计算）
        if is_error:
            self.error_rate = (self.error_rate * (self.total_samples - 1) + 1) / self.total_samples
        else:
            self.error_rate = self.error_rate * (self.total_samples - 1) / self.total_samples

    @staticmethod
    def _length_bucket(length: int) -> str:
        if length < 50:
            return "short"
        if length < 200:
            return "medium"
        if length < 500:
            return "long"
        return "xlong"

    def to_prob_dict(self, attr: str = "finish_reasons") -> dict[str, float]:
        """转为概率分布。"""
        counter: Counter = getattr(self, attr)
        total = sum(counter.values())
        if total == 0:
            return {}
        return {k: v / total for k, v in counter.items()}


class ModelMonitor:
    """模型输出分布监控器（P15模型静默更新检测）。

    使用方式：
        monitor = ModelMonitor()
        # 建立基线
        for _ in range(100):
            monitor.record_baseline("stop", 150, False)
        # 监控新样本
        monitor.record_sample("stop", 160, False)
        report = monitor.check_drift()
        if report["is_drifted"]:
            # 告警：可能模型静默更新
            ...
    """

    def __init__(self, model_name: str = "") -> None:
        self.model_name = model_name
        self._baseline = OutputDistribution()
        self._current = OutputDistribution()

    def record_baseline(
        self,
        finish_reason: str,
        output_length: int,
        is_error: bool,
    ) -> None:
        """记录基线样本（用于建立正常分布）。"""
        self._baseline.add_sample(finish_reason, output_length, is_error)

    def record_sample(
        self,
        finish_reason: str,
        output_length: int,
        is_error: bool,
    ) -> None:
        """记录监控样本（用于与基线对比）。"""
        self._current.add_sample(finish_reason, output_length, is_error)

    def check_drift(self) -> dict[str, object]:
        """检查分布漂移（P15模型静默更新检测）。

        Returns:
            dict: 包含 kl_divergence, is_drifted, error_rate_delta 等
        """
        result: dict[str, object] = {
            "model_name": self.model_name,
            "is_drifted": False,
            "kl_divergence": 0.0,
            "error_rate_delta": 0.0,
            "baseline_samples": self._baseline.total_samples,
            "current_samples": self._current.total_samples,
            "alert": "",
        }

        # 样本不足，跳过
        if (self._baseline.total_samples < MIN_SAMPLES_FOR_KL
                or self._current.total_samples < MIN_SAMPLES_FOR_KL):
            result["alert"] = "insufficient_samples"
            return result

        # 计算KL散度（finish_reason分布）
        kl = self._kl_divergence(
            self._baseline.to_prob_dict(),
            self._current.to_prob_dict(),
        )
        result["kl_divergence"] = round(kl, 4)

        # 错误率变化
        result["error_rate_delta"] = round(
            self._current.error_rate - self._baseline.error_rate, 4,
        )

        # 漂移判定
        if kl > KL_DIVERGENCE_ALERT_THRESHOLD:
            result["is_drifted"] = True
            result["alert"] = "model_output_drift_detected"
            logger.warning(
                "model_drift_detected model=%s kl=%.4f err_delta=%.4f",
                self.model_name, kl, result["error_rate_delta"],
            )

        return result

    @staticmethod
    def _kl_divergence(p: dict[str, float], q: dict[str, float]) -> float:
        """计算KL散度 KL(P||Q)。

        P=基线分布，Q=当前分布。
        使用拉普拉斯平滑处理零概率。
        """
        if not p or not q:
            return 0.0

        # 合并所有key
        all_keys = set(p.keys()) | set(q.keys())
        # 拉普拉斯平滑
        epsilon = 1e-10
        kl = 0.0
        for key in all_keys:
            p_val = p.get(key, epsilon)
            q_val = q.get(key, epsilon)
            if p_val > 0:
                kl += p_val * math.log(p_val / q_val)
        return max(kl, 0.0)  # KL散度非负

    def reset_current(self) -> None:
        """重置当前分布（用于新一轮监控）。"""
        self._current = OutputDistribution()
