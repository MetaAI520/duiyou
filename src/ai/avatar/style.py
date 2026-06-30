"""风格模仿核心 — EVAL-008/009。

基于用户风格特征生成去AI味的破冰消息。
80%确定性：模板化生成 + 风格特征注入
20%LLM：后续接入LLM润色（当前仅模板）
"""

from dataclasses import dataclass, field


@dataclass
class StyleProfile:
    """用户风格特征（从历史消息提取）。"""
    favorite_particles: list[str] = field(default_factory=list)  # 语气词：哈哈/嘿嘿/啊/呢
    punctuation_habits: list[str] = field(default_factory=list)  # 标点：.../！/～
    tone: str = "casual"  # casual/lively/calm
    signature_phrases: list[str] = field(default_factory=list)   # 标志性表达
    is_sufficient: bool = False  # 数据是否充足（EVAL-009边界）

    @property
    def has_data(self) -> bool:
        """是否有足够数据（至少1个语气词或1个标点习惯）。"""
        return bool(self.favorite_particles or self.punctuation_habits)


# 通用自然风格模板（EVAL-009：数据不足时使用）
GENERIC_TEMPLATES: tuple[str, ...] = (
    "最近在看什么？我前两天刷到一部还不错的",
    "周末有啥计划不？我在想要不要出去走走",
    "你那边天气咋样？今天还挺舒服的",
    "刚看到个好玩的，你平时刷到这种会点进去看吗",
    "你一般这个点在干嘛，我刚忙完",
)

# 兴趣话题模板（基于共同兴趣）
INTEREST_TEMPLATES: dict[str, tuple[str, ...]] = {
    "电影": (
        "你也看{topic}啊，最近有啥推荐的不",
        "哈哈{topic}这个我可以聊一天",
        "说到{topic}，你更喜欢哪种类型的",
    ),
    "诺兰": (
        "哈哈你也看诺兰啊，他的新片结局我真的...",
        "诺兰的电影每次看完都得想想，你最爱哪部",
    ),
    "露营": (
        "露营！上次我去差点被蚊子抬走哈哈",
        "你也喜欢露营？推荐过哪些营地",
    ),
    "吉他": (
        "吉他！我最近也在学，按和弦手疼",
        "你会弹啥歌？我还在练入门的",
    ),
    "美食": (
        "说到吃的我就来劲，你最爱啥菜系",
        "最近发现一家小店还不错，你平时爱吃辣不",
    ),
    "默认": (
        "哈哈{topic}这个有意思，多聊聊",
        "{topic}我也挺感兴趣的，你咋接触到的",
        "说到{topic}，你一般怎么玩",
    ),
}


def get_template(topic: str) -> str:
    """获取兴趣话题模板（无匹配用默认）。"""
    templates = INTEREST_TEMPLATES.get(topic, INTEREST_TEMPLATES["默认"])
    return templates[0] if templates else INTEREST_TEMPLATES["默认"][0]


def apply_style(template: str, style: StyleProfile) -> str:
    """将风格特征注入模板。

    80%确定性：注入语气词+标点习惯
    """
    if not style.has_data:
        return template

    result = template
    # 注入语气词（句首）
    if style.favorite_particles and not result.startswith(tuple(style.favorite_particles)):
        particle = style.favorite_particles[0]
        result = f"{particle}{result}"
    # 注入标点习惯（句尾）
    if style.punctuation_habits and not result.endswith(tuple(style.punctuation_habits)):
        # 如果句尾是句号/问号，替换为习惯标点
        if result.endswith(("。", "？", "！")):
            result = result[:-1] + style.punctuation_habits[0]
        else:
            result = result + style.punctuation_habits[0]
    return result


def generate_message(
    topic: str,
    style: StyleProfile,
) -> str:
    """生成破冰消息（EVAL-008/009）。

    Args:
        topic: 共同话题
        style: 用户风格特征（is_sufficient=False时用通用模板）

    Returns:
        str: 去AI味的破冰消息
    """
    # EVAL-009边界：数据不足用通用自然风格
    if not style.is_sufficient or not style.has_data:
        return get_template(topic).format(topic=topic) if "{" in get_template(topic) else get_template(topic)

    template = get_template(topic)
    # 模板填充
    if "{" in template:
        template = template.format(topic=topic)
    # 风格注入
    return apply_style(template, style)
