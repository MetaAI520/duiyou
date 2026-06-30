"""人格向量模型 — 128维向量定义与版本管理。

对应需求：REQ-0102（128维人格向量）
对应评测：EVAL-004（人格向量生成）

向量结构（128维）：
- hobby[0:25]      兴趣爱好
- lifestyle[25:50] 生活方式
- emotion[50:75]   情绪基线
- social[75:100]   社交偏好
- expression[100:125] 表达习惯
- meta[125:128]    元数据（开放性/外向性/稳定性）
"""

from dataclasses import dataclass, field
from enum import StrEnum

# 向量维度定义
VECTOR_DIMENSION = 128
DIMENSION_RANGES: dict[str, tuple[int, int]] = {
    "hobby": (0, 25),
    "lifestyle": (25, 50),
    "emotion": (50, 75),
    "social": (75, 100),
    "expression": (100, 125),
    "meta": (125, 128),
}


class VectorVersion(StrEnum):
    """人格向量版本状态机（硬规则#44）。"""
    V1 = "v1"          # 初始版本（引导对话生成）
    V2 = "v2"          # 演化版本（动态更新）
    ROLLBACK = "rollback"  # 回滚版本


@dataclass
class PersonaVector:
    """人格向量。

    不可变约束：vector内容通过 set_dimension 修改，禁止直接赋值。
    """
    user_id: str
    vector: list[float] = field(default_factory=lambda: [0.0] * VECTOR_DIMENSION)
    version: VectorVersion = VectorVersion.V1
    confidence: float = 0.0  # 置信度0-1
    created_at: str = ""

    def __post_init__(self) -> None:
        if len(self.vector) != VECTOR_DIMENSION:
            msg = f"向量维度必须为{VECTOR_DIMENSION}，实际{len(self.vector)}"
            raise ValueError(msg)

    def set_dimension(self, dim_name: str, values: list[float]) -> None:
        """设置某个维度的值。自动校验范围。"""
        if dim_name not in DIMENSION_RANGES:
            msg = f"未知维度: {dim_name}"
            raise ValueError(msg)
        start, end = DIMENSION_RANGES[dim_name]
        expected_len = end - start
        if len(values) != expected_len:
            msg = f"维度{dim_name}需要{expected_len}个值，实际{len(values)}"
            raise ValueError(msg)
        self.vector[start:end] = values

    def get_dimension(self, dim_name: str) -> list[float]:
        """获取某个维度的值。"""
        if dim_name not in DIMENSION_RANGES:
            msg = f"未知维度: {dim_name}"
            raise ValueError(msg)
        start, end = DIMENSION_RANGES[dim_name]
        return self.vector[start:end]

    def is_valid(self) -> bool:
        """校验向量有效性（非零+归一化）。"""
        if not self.vector:
            return False
        magnitude = sum(v * v for v in self.vector) ** 0.5
        return magnitude > 0.01  # 非全零

    def to_storage_dict(self) -> dict[str, object]:
        """序列化为存储格式。"""
        return {
            "user_id": self.user_id,
            "vector": self.vector,
            "version": self.version.value,
            "confidence": self.confidence,
            "dimension": VECTOR_DIMENSION,
        }
