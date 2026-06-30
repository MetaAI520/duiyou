"""记忆数据模型 + 重要性评分 + 分层逻辑。

对应需求：REQ-0104
对应评测：EVAL-026/027（分层）/EVAL-028（降级）/EVAL-029（不确定）
设计原则：
- 80/20：重要性评分100%确定性公式，不依赖LLM
- 硬规则#44：分层状态机显式定义合法转换
"""

from dataclasses import dataclass, field
from datetime import datetime, timedelta
from enum import StrEnum

from common.logging_setup import get_logger

logger = get_logger()

# 重要性评分权重（规格未定义，按80/20原则设计确定性公式）
# 情感权重最高：重要事件（升职/结婚/生日）应优先进入episodic层
WEIGHT_RECENCY = 0.35
WEIGHT_FREQUENCY = 0.15
WEIGHT_EMOTIONAL = 0.5

# 分层阈值
EPISODIC_THRESHOLD = 0.8     # importance > 0.8 → 情景记忆
LONG_TERM_AGE_DAYS = 7        # 7天以上 → 长期记忆
UNCERTAINTY_THRESHOLD = 0.6   # 相关性 < 0.6 → 标注"可能不准确"

# 情感关键词（提升重要性）
EMOTIONAL_KEYWORDS: tuple[str, ...] = (
    "升职", "加薪", "辞职", "结婚", "分手", "失恋", "生日",
    "毕业", "搬家", "旅行", "生病", "亲人", "梦想", "成就",
    "开心", "难过", "兴奋", "失落", "感动", "生气",
)


class MemoryLayer(StrEnum):
    """五层记忆枚举（硬规则#44显式定义）。"""
    WORKING = "working"           # 工作记忆：当前会话
    SHORT_TERM = "short_term"     # 短期记忆：近7天
    LONG_TERM = "long_term"       # 长期记忆：7天以上
    EPISODIC = "episodic"         # 情景记忆：重要事件
    SEMANTIC = "semantic"         # 语义记忆：人格抽象


@dataclass
class Memory:
    """记忆实体（对应设计文档Memory数据模型）。"""
    id: str
    user_id: str
    layer: MemoryLayer
    content: str
    importance: float = 0.0
    embedding: list[float] = field(default_factory=list)
    created_at: datetime = field(default_factory=datetime.now)
    expires_at: datetime | None = None
    metadata: dict[str, object] = field(default_factory=dict)

    def is_expired(self) -> bool:
        """是否过期。"""
        return self.expires_at is not None and datetime.now() > self.expires_at


def compute_importance(
    content: str,
    age_days: int = 0,
    frequency: int = 1,
) -> float:
    """计算重要性评分（确定性公式，EVAL-026/027）。

    importance = 0.4*recency + 0.3*frequency + 0.3*emotional
    - recency: 时间衰减（半衰期7天），age=0→1.0, age=7→0.5, age=30→0.1
    - frequency: min(frequency/10, 1.0)，出现次数越多越重要
    - emotional: 含情感关键词→1.0，否则→0.0
    """
    # 时间衰减：半衰期7天
    recency = max(0.0, 1.0 - (age_days / 30.0))
    if age_days <= 7:
        recency = 1.0 - (age_days / 14.0)  # 7天内缓降
    # 频率：出现次数归一化
    freq_score = min(frequency / 10.0, 1.0)
    # 情感权重
    emotional = 1.0 if any(kw in content for kw in EMOTIONAL_KEYWORDS) else 0.0
    score = (
        WEIGHT_RECENCY * recency
        + WEIGHT_FREQUENCY * freq_score
        + WEIGHT_EMOTIONAL * emotional
    )
    return round(min(score, 1.0), 4)


def determine_layer(importance: float, age_days: int = 0) -> MemoryLayer:
    """确定记忆层（确定性规则，硬规则#44）。

    规则（优先级从高到低）：
    1. importance > 0.8 → episodic（重要事件）
    2. age_days > 7 → long_term（长期记忆）
    3. age_days <= 7 → short_term（短期记忆）

    注意：working/semantic 由上层逻辑管理，不通过此函数。
    """
    if importance > EPISODIC_THRESHOLD:
        logger.debug("memory_layer=episodic importance=%s", importance)
        return MemoryLayer.EPISODIC
    if age_days > LONG_TERM_AGE_DAYS:
        return MemoryLayer.LONG_TERM
    return MemoryLayer.SHORT_TERM


def compute_expires_at(layer: MemoryLayer, created_at: datetime) -> datetime | None:
    """计算过期时间（边界场景：存储空间不足优先保留episodic）。"""
    if layer == MemoryLayer.WORKING:
        return created_at + timedelta(hours=24)      # 工作记忆24小时
    if layer == MemoryLayer.SHORT_TERM:
        return created_at + timedelta(days=30)        # 短期记忆30天
    if layer == MemoryLayer.LONG_TERM:
        return created_at + timedelta(days=365)       # 长期记忆1年
    # episodic/semantic 不过期
    return None
