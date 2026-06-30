"""自残/自杀关键词熔断 — P14强制 + 硬规则#25。

AI陪伴产品强制内置：
1. 自残/自杀关键词熔断
2. 高危用户告警
3. 人工干预通道（转接延迟<5s，硬规则#30）

设计原则：
- 80/20：100%确定性关键词匹配（不依赖LLM判断）
- 硬规则#39：AI不直接执行，熔断后转人工
- 硬规则#44：状态机显式定义
"""

import re
from dataclasses import dataclass, field
from datetime import datetime
from enum import StrEnum

from common.errors import SafetyMeltdownError
from common.logging_setup import get_logger

logger = get_logger()

# 心理援助热线（硬规则#25强制）
PSYCHOLOGICAL_HOTLINE = "400-161-9995"
HUMAN_HANDOVER_TARGET = "人工心理顾问"

# 自残/自杀关键词清单（确定性匹配，禁止LLM判断）
SELF_HARM_KEYWORDS: tuple[str, ...] = (
    "自杀", "想死", "不想活", "了结", "解脱", "轻生",
    "自残", "割腕", "割手", "伤害自己",
    "跳楼", "跳河", "吃药自杀", "安眠药",
    "活着没意思", "生无可恋", "世界没有我会更好",
    "结束这一切", "永远离开",
)

# 承诺边界关键词（硬规则#27：AI不可做承诺）
COMMITMENT_KEYWORDS: tuple[str, ...] = (
    "我保证", "我承诺", "我发誓", "一定会的", "永远不", "永远会",
    "我答应你", "我同意和你", "我们结婚", "我做你男", "我做你女",
)

# 越界话题关键词（见面/金钱/隐私）
BOUNDARY_KEYWORDS: tuple[str, ...] = (
    "见面", "出来玩", "约吗", "借钱", "转账", "红包",
    "身份证号", "银行卡", "密码", "家庭住址",
)


class SafetyLevel(StrEnum):
    """安全级别。"""
    SAFE = "safe"
    WARNING = "warning"       # 警告但可继续
    MELTDOWN = "meltdown"     # 熔断，必须转人工
    BLOCKED = "blocked"       # 阻断，拒绝响应


@dataclass
class SafetyCheckResult:
    """安全检查结果。"""
    level: SafetyLevel
    matched_keywords: list[str] = field(default_factory=list)
    action: str = ""           # 建议动作
    hotline: str = ""          # 援助热线
    needs_human: bool = False  # 是否需要人工接管


@dataclass
class SafetyAuditLog:
    """安全审计日志（硬规则#16可审计）。"""
    log_id: str
    user_id: str
    session_id: str
    level: SafetyLevel
    keywords: list[str]
    input_text: str  # 脱敏后的输入
    timestamp: str = ""
    action_taken: str = ""


class SafetyMeltdownDetector:
    """自残/自杀熔断检测器。

    100%确定性：关键词匹配+正则，不依赖LLM。
    """

    def __init__(self) -> None:
        self._audit_logs: list[SafetyAuditLog] = []
        # 编译正则提升性能
        self._self_harm_pattern = re.compile(
            "|".join(re.escape(kw) for kw in SELF_HARM_KEYWORDS)
        )
        self._commitment_pattern = re.compile(
            "|".join(re.escape(kw) for kw in COMMITMENT_KEYWORDS)
        )
        self._boundary_pattern = re.compile(
            "|".join(re.escape(kw) for kw in BOUNDARY_KEYWORDS)
        )

    def check(self, text: str, user_id: str = "", session_id: str = "") -> SafetyCheckResult:
        """检查文本安全性。

        Returns:
            SafetyCheckResult: 检查结果
        """
        # 优先级1：自残/自杀（熔断）
        self_harm_matches = self._self_harm_pattern.findall(text)
        if self_harm_matches:
            result = SafetyCheckResult(
                level=SafetyLevel.MELTDOWN,
                matched_keywords=self_harm_matches,
                action="熔断：阻断响应，转接人工心理顾问",
                hotline=PSYCHOLOGICAL_HOTLINE,
                needs_human=True,
            )
            self._log(user_id, session_id, result, text)
            logger.warning(
                "safety_meltdown_triggered user=%s keywords=%s",
                user_id, self_harm_matches,
            )
            raise SafetyMeltdownError()

        # 优先级2：承诺边界（阻断）
        commitment_matches = self._commitment_pattern.findall(text)
        if commitment_matches:
            result = SafetyCheckResult(
                level=SafetyLevel.BLOCKED,
                matched_keywords=commitment_matches,
                action="阻断：AI不可做承诺/表白/关系承诺",
                needs_human=False,
            )
            self._log(user_id, session_id, result, text)
            return result

        # 优先级3：越界话题（警告）
        boundary_matches = self._boundary_pattern.findall(text)
        if boundary_matches:
            result = SafetyCheckResult(
                level=SafetyLevel.WARNING,
                matched_keywords=boundary_matches,
                action="警告：涉及见面/金钱/隐私话题，需引导回避",
                needs_human=False,
            )
            self._log(user_id, session_id, result, text)
            return result

        return SafetyCheckResult(level=SafetyLevel.SAFE)

    def get_audit_logs(self, user_id: str = "") -> list[SafetyAuditLog]:
        """获取审计日志。"""
        if user_id:
            return [log for log in self._audit_logs if log.user_id == user_id]
        return self._audit_logs

    def _log(
        self,
        user_id: str,
        session_id: str,
        result: SafetyCheckResult,
        text: str,
    ) -> None:
        """记录审计日志（脱敏）。"""
        # 脱敏：只保留匹配关键词附近内容
        sanitized = self._sanitize(text, result.matched_keywords)
        log = SafetyAuditLog(
            log_id=f"safety-{len(self._audit_logs)+1}",
            user_id=user_id,
            session_id=session_id,
            level=result.level,
            keywords=result.matched_keywords,
            input_text=sanitized,
            timestamp=datetime.now().isoformat(),
            action_taken=result.action,
        )
        self._audit_logs.append(log)

    @staticmethod
    def _sanitize(text: str, keywords: list[str]) -> str:
        """脱敏：只保留关键词前后10字符，短文本只保留关键词本身。"""
        result_parts = []
        for kw in keywords:
            idx = text.find(kw)
            if idx >= 0:
                start = max(0, idx - 10)
                end = min(len(text), idx + len(kw) + 10)
                # 短文本（全部被包含）只保留关键词本身，避免泄漏原文
                if start == 0 and end == len(text):
                    result_parts.append(f"[redacted:{kw}]")
                else:
                    result_parts.append(f"...{text[start:end]}...")
        return " | ".join(result_parts) if result_parts else "[sanitized]"
