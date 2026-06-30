# 设计系统 — 队友（duiyou）AI社交APP

> 阶段③ DESIGN | 产出日期：2026-06-28
> 方法论：AISPC² v1.0 | P5 Chat-First | P14 伦理护栏 | 硬规则#11设计先行
> 关联：specs/00-vision.md / specs/10-requirements.md / specs/20-design.md

---

## 〇、设计哲学

> **"AI是第三主体"** —— 视觉系统必须能让人一眼分辨「这是AI说的」/「这是真人说的」/「这是系统说的」。

| 元素 | 视觉语言 | 圆角 | 底色 |
|------|----------|------|------|
| AI队友消息 | 暖橙渐变气泡 | 18px / 4px（异形） | AI色（橙） |
| AI替身消息 | 暖橙虚化气泡 | 18px / 4px（异形） | AI色（橙）+ 角标 |
| 真人消息 | 中性白/黑气泡 | 12px（统一） | 中性色 |
| 系统提示 | 顶/底贴边胶囊 | 999px（全圆） | 中性灰+边线 |

---

## 一、色彩系统

### 1.1 主色板（Primary — 队友橙）

队友品牌色取"陪伴的温度 + AI的未来感"复合情绪，主色为暖橙渐变，象征"日出/破冰时刻"。

| Token | Light | Dark | 用途 |
|-------|-------|------|------|
| `--brand-50` | #FFF4EB | #2A1A12 | 极浅底/AI气泡弱化背景 |
| `--brand-100` | #FFE3CC | #3A2415 | 选中态背景/次级填充 |
| `--brand-300` | #FFB47A | #FFA86A | 悬浮态/次级强调 |
| `--brand-500` | #FF7A3D | #FF7A3D | **主品牌色（核心按钮/AI气泡）** |
| `--brand-600` | #E85D1F | #FF6B2C | 按下态 |
| `--brand-700` | #B8451A | #C2541F | 强调文字/激活边线 |
| `--brand-gradient` | linear-gradient(135deg, #FF7A3D 0%, #FF4D8D 100%) | 同 | AI气泡/品牌渐变 |
| `--gradient-green` | linear-gradient(135deg, #1FAA59 0%, #0D9488 100%) | linear-gradient(135deg, #2BD171 0%, #14B8A6 100%) | 密友绿渐变（关系梯度/互动提醒） |
| `--gradient-blue` | linear-gradient(135deg, #1C7ED6 0%, #6366F1 100%) | linear-gradient(135deg, #4DABF7 0%, #818CF8 100%) | 好友蓝渐变（关系梯度/互动提醒） |
| `--gradient-neutral` | linear-gradient(135deg, #868E96 0%, #495057 100%) | linear-gradient(135deg, #A6A6B0 0%, #6B6B78 100%) | 匹配者灰渐变（关系梯度） |
| `--milestone-gold` | #D4A017 | #F5C842 | 里程碑金（高光回顾/成就徽章） |
| `--notification-dot` | #E03131 | #FF5A5A | 通知红点（未读徽章/新消息提示） |

**品牌色使用约束**：
- 主CTA（"开始聊天"/"发起匹配"）使用 `--brand-500` 实色
- AI元素（队友/替身/握手卡片）使用 `--brand-gradient` 渐变
- 真人元素**禁止**使用品牌色，保持中性

### 1.2 语义色（Semantic）

| 语义 | Token | Light | Dark | 使用场景 |
|------|-------|-------|------|----------|
| 成功 | `--success-500` | #1FAA59 | #2BD171 | 匹配成功/消息已送达 |
| 警告 | `--warning-500` | #F59E0B | #FBB040 | 单会话token接近上限/未成年人使用时长预警 |
| 危险 | `--danger-500` | #E03131 | #FF5A5A | 错误/熔断/AI暴露告知 |
| 信息 | `--info-500` | #1C7ED6 | #4DABF7 | 提示/系统通知 |
| 危机 | `--crisis-500` | #C92A2A | #D63333 | **自残/自杀关键词熔断专用色**（P14强制） |

**危机色硬约束**：自残/自杀熔断界面、危机干预入口、AI暴露熔断通知**必须**使用 `--crisis-500`，与普通 `danger` 视觉区分（更深的红+呼吸动效提示紧急性）。

### 1.3 中性色（Neutral — 10级灰阶）

| Token | Light | Dark | 用途 |
|-------|-------|------|------|
| `--n-0` | #FFFFFF | #0A0A0C | 纯背景/气泡 |
| `--n-50` | #F8F9FA | #15151A | 页面底色 |
| `--n-100` | #F1F3F5 | #1E1E25 | 卡片/输入框底 |
| `--n-200` | #E9ECEF | #2A2A33 | 分割线/禁用边线 |
| `--n-300` | #DEE2E6 | #3A3A45 | 边线/次级图标 |
| `--n-400` | #ADB5BD | #5C5C68 | 三级文字/占位符 |
| `--n-500` | #868E96 | #7C7C88 | 次级文字 |
| `--n-600` | #495057 | #A6A6B0 | 正文 |
| `--n-700` | #343A40 | #D8D8E0 | 标题 |
| `--n-900` | #212529 | #FFFFFF | 最高对比（黑底白字） |

---

## 二、字体系统

### 2.1 字体族

| 平台 | 中文字族 | 英文字族 | 数字字族 |
|------|----------|----------|----------|
| iOS | PingFang SC | SF Pro Text | SF Pro Display |
| Android | Noto Sans SC | Roboto | Roboto |
| 通用兜底 | system-ui, -apple-system, "Helvetica Neue", "Microsoft YaHei" | | |

**数字字族约束**：所有时间、计数、token等数字统一使用 SF Pro Display / Roboto（等宽数字），避免聊天列表时间错位。

### 2.2 字号体系（Type Scale — Major Third 1.25）

| Token | 字号 | 行高 | 字重 | 用途 |
|-------|------|------|------|------|
| `--text-display` | 32px | 40px | 700 | 启动页/Onboarding标题 |
| `--text-h1` | 24px | 32px | 700 | 页面标题 |
| `--text-h2` | 20px | 28px | 600 | 区块标题 |
| `--text-h3` | 18px | 26px | 600 | 卡片标题 |
| `--text-body-lg` | 16px | 24px | 400 | 重要正文 |
| `--text-body` | 14px | 22px | 400 | 默认正文 |
| `--text-body-sm` | 13px | 20px | 400 | 辅助说明 |
| `--text-caption` | 12px | 18px | 400 | 标签/时间戳 |
| `--text-micro` | 11px | 16px | 500 | 单位/角标 |

### 2.3 排版原则

- **聊天消息体**使用 16px / 24px 行高（移动端聊天最佳阅读密度）
- **AI队友人格画像**使用 18px / 28px（更显重要）
- **危机干预文字**使用 16px / 24px + `--crisis-500` 颜色
- **中文每行不超过 22 字**（含标点），英文每行不超过 35 字符
- **禁止全大写中文标题**；英文标题用 `text-transform: uppercase` + letter-spacing 0.5px

---

## 三、间距网格（4pt Baseline Grid）

### 3.1 原子Token

| Token | 值 | 用途 |
|-------|-----|------|
| `--space-0` | 0px | 无间距 |
| `--space-1` | 2px | 极小间距（图标内边距） |
| `--space-2` | 4px | 文字行内间距 |
| `--space-3` | 8px | 元素内紧凑间距 |
| `--space-4` | 12px | 列表项间距 |
| `--space-5` | 16px | **基础间距单位**（卡片内边距） |
| `--space-6` | 20px | 卡片间距 |
| `--space-7` | 24px | 区块间距 |
| `--space-8` | 32px | 大区块间距 |
| `--space-9` | 40px | 页面顶部安全间距 |
| `--space-10` | 48px | 页面区块分隔 |
| `--space-11` | 64px | 页面顶部Hero |
| `--space-12` | 80px | 页面底部安全间距 |

### 3.2 复合规则

| 场景 | 间距组合 |
|------|----------|
| 卡片内边距 | `--space-5` (16px) |
| 卡片间距 | `--space-6` (20px) |
| 区块间距 | `--space-7` (24px) |
| 页面左右安全边距 | `--space-5` (16px) |
| 顶部状态栏到内容 | `--space-9` (40px) |
| 底部Tab Bar到内容 | `--space-12` (80px) |
| 聊天气泡间垂直间距 | `--space-3` (8px) |
| 同一用户连续消息间距 | `--space-1` (2px) |
| 列表项垂直间距 | `--space-4` (12px) |
| 模态框内边距 | `--space-7` (24px) |
| 头像到昵称 | `--space-3` (8px) |
| 昵称到消息预览 | `--space-2` (4px) |

---

## 四、圆角规范（关键差异化设计）

> **设计哲学**："看圆角就能分辨这是谁说的"——AI异形 / 真人统一 / 系统全圆。

### 4.1 圆角Token

| Token | 值 | 用途 |
|-------|-----|------|
| `--radius-none` | 0px | 分割线/全屏遮罩 |
| `--radius-sm` | 4px | 标签/Tag |
| `--radius-md` | 8px | 输入框/小按钮 |
| `--radius-lg` | 12px | **真人消息气泡/卡片** |
| `--radius-xl` | 16px | 模态框/大卡片 |
| `--radius-2xl` | 20px | 启动页主插画容器 |
| `--radius-full` | 9999px | 头像/系统胶囊/Tag全圆 |

### 4.2 语义圆角映射（关键）

| 元素 | 圆角规则 | 视觉示例 |
|------|----------|----------|
| **AI队友消息气泡** | 右上 18px + 其他三角 4px（"猫耳"形） | `border-radius: 4px 18px 18px 18px` |
| **AI替身消息气泡** | 同上 + 角标徽章 | 同上 + 右上角"🤖AI"徽章 |
| **真人消息气泡（自己）** | 右上 4px + 其他三角 18px | `border-radius: 18px 4px 18px 18px` |
| **真人消息气泡（对方）** | 全 12px 统一 | `border-radius: 12px` |
| **系统提示/Toast** | 全圆胶囊 | `border-radius: 9999px` |
| **接管提示横幅** | 16px 大圆角 | `border-radius: 16px` |
| **AI握手结果卡片** | 20px + 顶部品牌渐变边 | `border-radius: 20px` |
| **对方画像卡片** | 16px + 头像圆角 9999px | — |
| **AI队友头像** | 全圆 + 渐变描边 | `border-radius: 9999px` |
| **真人头像** | 全圆 | `border-radius: 9999px` |
| **输入框**| 输入框 | 统一 12px（Chat输入框属中性，不参与AI异形） | `border-radius: 12px` |
| **AI替身"接管"按钮** | 9999px 全圆 + 品牌色 | `border-radius: 9999px` |

**硬约束**：
- 真人消息气泡**禁止**使用异形圆角，必须全 12px（避免视觉混淆）
- AI元素**禁止**使用纯 12px 标准圆角，必须用 4px+18px 异形（强化"AI身份")
- 系统提示**禁止**使用方角，必须 9999px 全圆

---

## 五、暗色模式（Dark Mode — 强制）

### 5.1 切换策略

- **自动**：跟随系统（iOS/Android 主题）
- **手动**：用户可在"我的→外观"中强制 Light/Dark/跟随系统
- **默认值**：Dark（契合"夜聊"+"AI未来感"双重心智）

### 5.2 Light/Dark 完整色彩映射

| 元素 | Light | Dark |
|------|-------|------|
| 页面底色 | `--n-50` #F8F9FA | `--n-0` #0A0A0C |
| 卡片底色 | `--n-0` #FFFFFF | `--n-100` #1E1E25 |
| 一级文字 | `--n-900` #212529 | `--n-900` #FFFFFF |
| 二级文字 | `--n-600` #495057 | `--n-600` #A6A6B0 |
| 三级文字 | `--n-500` #868E96 | `--n-500` #7C7C88 |
| 分割线 | `--n-200` #E9ECEF | `--n-200` #2A2A33 |
| AI气泡背景 | `--brand-gradient` | `--brand-gradient`（不变） |
| AI气泡文字 | #FFFFFF | #FFFFFF |
| 真人消息（自己）底 | `--brand-500` | `--brand-500` + 1px `--brand-300` 描边（强化夜间区分） |
| 真人消息（自己）文字 | #FFFFFF | #FFFFFF |
| 真人消息（对方）底 | `--n-100` #F1F3F5 | `--n-200` #2A2A33 |
| 真人消息（对方）文字 | `--n-900` | `--n-900` |
| 输入框底 | `--n-0` | `--n-100` |
| 输入框文字 | `--n-900` | `--n-900` |
| 占位符 | `--n-400` | `--n-500` |
| 阴影 | `0 2px 8px rgba(0,0,0,0.06)` | `0 2px 8px rgba(0,0,0,0.4)` |
| AI队友头像描边 | `--brand-gradient` 2px | 同 |

### 5.3 暗色模式适配原则

- **品牌色不降饱和度**：`--brand-500` 在 Dark 下使用 `#FF7A3D`（与 Light 一致），但搭配白文字确保对比度
- **避免纯黑**：`--n-0` Dark 为 `#0A0A0C`（非纯黑），减少 OLED 屏幕的"黑块"感
- **AI气泡渐变保持**：`--brand-gradient` 在两种模式下保持一致，强化AI品牌识别
- **图片自适应**：所有插画/插图素材提供 Light/Dark 双版本，自动切换

### 5.4 主题切换动效

- 切换时长：200ms
- 缓动：`cubic-bezier(0.4, 0, 0.2, 1)`
- 同时切换：底色、文字色、卡片色、阴影、图标
- **禁止**切换时整屏闪烁（避免刺眼）

---

## 六、组件库

### 6.1 核心组件清单

| 组件 | 说明 | Figma Component |
|------|------|-----------------|
| Button | 主/次/文字三态 + Loading + Disabled | ✓ |
| Input | 单行/多行/带前缀/带后缀 | ✓ |
| ChatBubble | AI/替身/真人(自己)/真人(对方)/系统 | ✓ |
| Avatar | 默认/AI队友/真人/群组 + 在线状态 | ✓ |
| TopNav | 标准/带搜索/带操作 | ✓ |
| TabBar | 主导航 4 Tab | ✓ |
| ChatListItem | 单条对话/带未读/带@/带草稿 | ✓ |
| Card | 基础卡片/握手结果卡片/画像卡片 | ✓ |
| Modal | 居中/底部抽屉/全屏 | ✓ |
| Toast | 顶部/居中/底部 | ✓ |
| Tag | 默认/可关闭/可点击 | ✓ |
| Switch | 默认/Disabled | ✓ |
| Progress | 线性/环形/分段 | ✓ |
| Skeleton | 文字/头像/卡片 | ✓ |
| EmptyState | 图标+标题+描述+操作 | ✓ |
| InterestTagCloud | 兴趣标签云（REQ-1002） | ✓ |
| PersonalityChart | 人格雷达图（REQ-1001） | ✓ |
| TimelineNode | 互动时间线节点（REQ-1101） | ✓ |
| MilestoneCard | 里程碑高光回顾卡片（REQ-1102） | ✓ |
| GradientBadge | 关系梯度徽章（REQ-1201） | ✓ |
| ReminderCard | 互动提醒卡片（REQ-1202） | ✓ |
| AdviceCard | AI关系建议卡片（REQ-1203） | ✓ |
| NotificationItem | 通知列表项（REQ-1302） | ✓ |
| ShareCard | 分享卡片（REQ-1401/1403） | ✓ |
| InviteCodeBadge | 邀请码徽章（REQ-1402） | ✓ |
| FeedCard | 动态卡片（REQ-0701） | ✓ |
| CoCreatePreview | AI共创内容预览（REQ-0702） | ✓ |
| SortToggle | 排序切换（推荐/最新），高度36px，字号14px，激活态下划线2px `--brand-500` | ✓ |

### 6.2 状态机（核心组件）

#### Button 状态机
```
[Idle] ──tap──→ [Pressed] ──release──→ [Loading] ──success──→ [Success]
   ↑                │                      │                     │
   └──────default───┘                      └──error──→ [Error] ──┘
                                  ↑
                              [Disabled] (no transition)
```

#### ChatBubble 状态机
```
[Composing] ──send──→ [Sending] ──success──→ [Sent] ──read──→ [Read]
     │                    │                       │               │
     └─discard─→[Draft]   └──fail──→[Failed]      └─recall──→[Recalled]
                                            │
                                       [Resend] → [Sending]
```

#### AI 替身状态机（关键）
```
[Idle] ──match──→ [Handshaking] ──ok──→ [Icebreaking(round 0)]
                                            │
                                    ┌───────┼───────┐
                                    ↓       ↓       ↓
                              [Round 1] [Round 2] [Round 3]
                                    │       │       │
                                    └───────┴───────┴──→ [TakeoverNeeded]
                                                                    ↓
                                                          [Handoff] ──→ [HumanControlled]
                                                                    │
                                                              [CircuitBreaker]（对方识别AI）
                                                                    ↓
                                                            [CircuitBroken] ──→ [RevealTruth]
```

### 6.3 页面布局（Organisms）

> 以下6个页面布局对应新增模块需求，响应式断点：Mobile 360-428px / Tablet 768px+。

#### ProfilePage — 个人主页（REQ-1001/1002/1003）

| 属性 | 值 |
|------|-----|
| 用途 | 展示用户AI灵魂画像、数字人设卡、支持编辑 |
| 子组件 | Avatar, InterestTagCloud, PersonalityChart, Button(Primary/Secondary), Tag, ShareCard, Modal |
| 顶部区 | 头像(80px全圆)+昵称(`--text-h2`)+个性签名(`--text-body-sm`)+编辑按钮 |
| 画像区 | PersonalityChart(雷达图)+灵魂画像摘要文字(`--text-body`) |
| 标签区 | InterestTagCloud(兴趣标签+人格标签) |
| 操作区 | 分享按钮(生成ShareCard)+编辑按钮 |
| 隐私提示 | 可见性设置标签(`--text-caption`+`--n-500`) |
| 响应式 | Mobile: 单列全宽 / Tablet: 最大640px居中 |

#### MemoryCorridorPage — 记忆回廊（REQ-1101/1102/1103）

| 属性 | 值 |
|------|-----|
| 用途 | 展示用户与好友的互动时间线、高光回顾、支持记忆检索 |
| 子组件 | TimelineNode, MilestoneCard, TopNav(带返回), EmptyState, Skeleton, Search(Input) |
| 顶部区 | 好友头像+昵称+关系梯度徽章(GradientBadge)+搜索入口 |
| 时间线区 | TimelineNode垂直排列，连接线(`--n-200` 2px)，节点间间距`--space-7`(24px) |
| 里程碑区 | MilestoneCard横向滑动，间距`--space-5`(16px)，卡片宽度280px |
| 空状态 | EmptyState(图标+标题+描述) |
| 响应式 | Mobile: 单列全宽 / Tablet: 最大720px居中 |

#### RelationshipPage — 关系管家（REQ-1201/1202/1203）

| 属性 | 值 |
|------|-----|
| 用途 | 展示与某好友的关系详情、梯度、互动提醒、AI建议 |
| 子组件 | GradientBadge, ReminderCard, AdviceCard, Card, Progress, Button(Ghost) |
| 梯度区 | GradientBadge(关系梯度徽章)+Progress(环形，关系分数0-100) |
| 维度区 | 4个维度Progress(线性)：互动频次/对话深度/人格契合度/互动时长 |
| 提醒区 | ReminderCard(最近一次互动提醒)+下次提醒倒计时 |
| 建议区 | AdviceCard列表(AI生成的关系建议) |
| 操作区 | 手动调整梯度(Button Ghost)+关闭提醒 |
| 响应式 | Mobile: 单列全宽 / Tablet: 最大640px居中 |

#### NotificationCenter — 通知中心（REQ-1301/1302/1303）

| 属性 | 值 |
|------|-----|
| 用途 | 展示应用内通知列表，支持分类筛选、已读/未读、全部已读 |
| 子组件 | NotificationItem, TopNav(带筛选Tab), EmptyState, Tag, Button(Ghost) |
| 筛选栏 | 横向滚动Tag：全部/消息/匹配/互动/系统，激活态`--brand-500` |
| 列表区 | NotificationItem垂直排列，间距`--space-4`(12px)，未读项`--brand-50`底色 |
| 操作栏 | "全部已读"按钮(Button Ghost)+通知设置入口 |
| 空状态 | EmptyState(图标+"暂无通知") |
| 响应式 | Mobile: 单列全宽 / Tablet: 最大640px居中 |

#### FeedPage — 动态页（REQ-0701）

| 属性 | 值 |
|------|-----|
| 用途 | 展示AI策展动态流，支持图文动态发布、点赞/评论 |
| 子组件 | FeedCard, TopNav(带搜索+Tabs), Skeleton, EmptyState, Button(Primary), Modal |
| 顶部区 | 搜索框(Search 36px)+排序切换(推荐/时间序) |
| 动态流 | FeedCard垂直排列，间距`--space-6`(20px)，卡片宽度100% |
| 发布入口 | 右下角FAB按钮(Button Primary-Gradient 52px圆形) |
| 加载态 | 3张Skeleton卡片依次流光扫过 |
| 空状态 | EmptyState(图标+"暂无动态，去发现新朋友吧") |
| 响应式 | Mobile: 单列全宽 / Tablet: 最大640px居中，卡片内容最大608px（保留32px边距） |

#### ShareFlow — 分享流程（REQ-1401/1402/1403）

| 属性 | 值 |
|------|-----|
| 用途 | 灵魂画像/高光回顾/握手结果分享卡片生成+邀请好友流程 |
| 子组件 | ShareCard, InviteCodeBadge, Modal(底部抽屉), Button(Primary/Primary-Gradient), Toast |
| 生成态 | 加载动画(share-card-generate 1200ms)→ShareCard预览 |
| 分享面板 | Modal底部抽屉：微信/QQ/微博/复制链接 4个分享渠道 |
| 邀请码 | InviteCodeBadge(邀请码+复制按钮) |
| 成功反馈 | Toast(Success："分享卡片已生成") |
| 错误态 | Toast(Error："生成失败，请重试")+重试按钮 |
| 响应式 | Mobile: 全屏Modal / Tablet: 居中Modal 480px宽 |

---

## 七、组件变体

### 7.1 Button 变体

| 变体 | 高度 | 圆角 | 背景 | 文字 | 边框 | Hover |
|------|------|------|------|------|------|------|
| Primary | 44px | 12px | `--brand-500` | #FFFFFF | 无 | `--brand-300` |
| Primary-Gradient | 44px | 12px | `--brand-gradient` | #FFFFFF | 无 | 渐变 90% 透明度 |
| Secondary | 44px | 12px | `--n-0` | `--brand-500` | 1px `--brand-500` | `--brand-50` |
| Tertiary | 44px | 8px | 透明 | `--brand-500` | 无 | `--brand-50` |
| Ghost | 36px | 8px | 透明 | `--n-600` | 无 | `--n-100` |
| Danger | 44px | 12px | `--danger-500` | #FFFFFF | 无 | `--danger-500` 80% |
| Crisis（自残熔断专用） | 48px | 12px | `--crisis-500` | #FFFFFF | 无 | `--crisis-500` 80% |
| Disabled | 44px | 12px | `--n-200` | `--n-400` | 无 | — |

**按钮状态**：所有变体共享 Loading 状态（非独立变体）。Loading 态下背景保留原色、文字替换为旋转 Spinner（16px）+ "处理中..." 文字，按钮不可点击。

**按钮尺寸变体**：
- Large：52px（首屏主CTA / FAB 圆形按钮）
- Medium：44px（默认）
- Small：32px（次级操作）
- Mini：24px（行内操作）

**FAB 按钮（Floating Action Button）**：
- 变体：Button Large + Variant=Primary-Gradient + Shape=Circle
- 尺寸：52×52px 圆形，`--radius-full`
- 位置：右下角固定，距右 `--space-5`（16px），距底 `--space-12`（80px，含 TabBar）
- 图标：24px 白色线性图标
- 阴影：`0 4px 16px rgba(255,122,61,0.4)`（品牌色投影）

**按钮图标变体**：
- 仅图标：44×44px 方形 + 12px 圆角
- 图标+文字：左图右文，间距 8px
- 仅文字：纯文字按钮

### 7.2 Input 变体

| 变体 | 高度 | 背景 | 边框 | 文字 |
|------|------|------|------|------|
| Default | 44px | `--n-0` | 1px `--n-200` | `--n-900` |
| Focused | 44px | `--n-0` | 2px `--brand-500` | `--n-900` |
| Error | 44px | `--n-0` | 1px `--danger-500` | `--n-900` |
| Disabled | 44px | `--n-50` | 1px `--n-200` | `--n-400` |
| Filled（带内容） | 44px | `--n-0` | 1px `--n-300` | `--n-900` |
| Chat（聊天输入框） | auto min 44px | `--n-100` | 无 | `--n-900` |
| Search | 36px | `--n-100` | 无 | `--n-900` |

**输入框状态机**：
```
[Empty] ──focus──→ [Focused] ──type──→ [Filled] ──blur──→ [Filled]
                       │                     │
                       └──blur──→[Empty]   └──validate fail──→ [Error]
```

### 7.3 状态组件变体

| 组件 | 状态 |
|------|------|
| ChatListItem | Default / Unread / @me / Draft / Pinned / Muted / Disabled |
| Avatar | Default / Online / Away / Busy / Offline / Loading |
| Tag | Default / Active / Closable / Disabled |
| Switch | Off / On / Disabled-Off / Disabled-On / Loading |
| Toast | Info / Success / Warning / Error / Crisis |
| EmptyState | Loading / Empty / Error / NoPermission / NoNetwork |
| Modal | Open / Closing / Confirming / Error |

### 7.4 聊天气泡变体（关键差异化）

| 类型 | 圆角 | 背景 | 文字色 | 角标 | 宽度 |
|------|------|------|--------|------|------|
| AI队友消息 | 4,18,18,18 | `--brand-gradient` | #FFFFFF | 无 | max 75% |
| AI替身消息 | 4,18,18,18 | `--brand-gradient` 60% | #FFFFFF | "🤖AI"徽章 | max 75% |
| 真人消息(自己) | 18,4,18,18 | `--brand-500` | #FFFFFF | 无 | max 75% |
| 真人消息(对方) | 12,12,12,12 | `--n-100`(L) / `--n-200`(D) | `--n-900` | 无 | max 75% |
| 系统提示 | 9999 全圆 | `--n-200` | `--n-600` | 无 | auto |
| 时间分割线 | 9999 全圆 | `--n-200` 50%透明 | `--n-500` | 无 | auto |
| 撤回消息 | 12,12,12,12 | `--n-100` | `--n-400`斜体 | "已撤回" | max 75% |
| AI撤回 | 4,18,18,18 | `--n-100` | `--n-400`斜体 | "AI队友已撤回" | max 75% |
| 失败消息 | 18,4,18,18 | `--n-100` | `--n-900` | "⚠️发送失败 重发" | max 75% |
| 接管提示横幅 | 16,16,16,16 | `--brand-50`(L) / `--brand-700`20%(D) | `--brand-700` | "⚡该你上场了" | 100% |
| 握手结果卡片 | 20,20,20,20 | `--n-0` + 顶部渐变 | `--n-900` | 无 | 100% |
| 对方画像卡片 | 16,16,16,16 | `--n-0` | `--n-900` | 头像 | 100% |

---

## 八、图标系统

### 8.1 图标库

- **主库**：Lucide Icons（开源、跨平台、风格统一）
- **扩展**：自研 AI 专属图标（破冰/握手/替身/AI队友等）

### 8.2 尺寸

| Token | 尺寸 | 用途 |
|-------|------|------|
| `--icon-xs` | 12px | 角标/装饰 |
| `--icon-sm` | 16px | 列表项/按钮内 |
| `--icon-md` | 20px | 导航/工具栏 |
| `--icon-lg` | 24px | 标题/重要操作 |
| `--icon-xl` | 32px | 大按钮/插画 |
| `--icon-2xl` | 48px | 空状态/启动页 |

### 8.3 图标风格约束

- **线性图标**：2px 描边，圆角端点
- **填充图标**：仅在 Active/Pressed 状态使用
- **AI 专属图标**：
  - 🤖 替身徽章（圆形 + 机器人剪影）
  - 🔗 AI握手（双圆环交握）
  - ⚡ 真人接管（闪电 + 人物）
  - 🛡️ AI防火墙（盾牌 + 锁）
  - 🚨 危机熔断（三角警告 + 心形）
  - 👁️ AI看到你（眼睛 + 心形）
  - 🎯 语义匹配（靶心 + 节点）

### 8.4 图标可访问性

- 所有图标必须有 `aria-label`（装饰性图标 `aria-hidden="true"`）
- 颜色对比度 ≥ 4.5:1
- 可点击图标触控区 ≥ 44×44px

---

## 九、动效规范

### 9.1 时长

| 场景 | 时长 |
|------|------|
| 微交互（按钮按下、状态切换） | 100-150ms |
| 组件出现（Modal、Toast、Tag） | 200-300ms |
| 页面转场 | 300-400ms |
| AI 思考反馈（"AI在输入"） | 800-1500ms（随机） |
| 破冰转场（AI→真人） | 600-800ms（仪式感） |
| 握手动画 | 1200ms（一次性） |
| 熔断揭示（AI暴露） | 300ms（快速） |
| 危机熔断 | 持续呼吸（1600ms循环） |

### 9.2 缓动函数

| 名称 | 曲线 | 用途 |
|------|------|------|
| `--ease-standard` | `cubic-bezier(0.4, 0, 0.2, 1)` | 默认通用 |
| `--ease-decelerate` | `cubic-bezier(0, 0, 0.2, 1)` | 入场（从快到慢） |
| `--ease-accelerate` | `cubic-bezier(0.4, 0, 1, 1)` | 退场（从慢到快） |
| `--ease-spring` | `cubic-bezier(0.34, 1.56, 0.64, 1)` | 弹性（破冰转场） |
| `--ease-emph` | `cubic-bezier(0.2, 0, 0, 1)` | 强调（熔断/危机） |

### 9.3 动效用途

| 动效 | 触发 | 效果 |
|------|------|------|
| 破冰转场 | AI 替身完成 3 轮 | AI 气泡渐隐 → 闪电图标放大 → 真人接管横幅滑入（`--ease-spring`） |
| AI 思考 | 用户发送消息 | 三个圆点循环跳动（800-1500ms 随机） |
| 握手结果 | 双方匹配成功 | 顶部握手图标旋转 360° + 共同话题卡片依次滑入（1200ms） |
| 真人接管 | 用户点击"该我上场" | 按钮按压 → 全屏闪白 → 回到聊天列表（600ms） |
| 熔断揭示 | 检测到"你是AI吗" | 屏幕顶部红色条滑入 + 弹窗 300ms 弹出 |
| 危机干预 | 检测到自残关键词 | 全屏红色 + 呼吸光晕（1600ms循环） + 求助热线 CTA 突出 |
| 加载中 | AI 服务调用 | Skeleton + 进度条（线性流动） |
| 消息发送 | 用户点击发送 | 消息从输入框位置弹射到对应位置（`--ease-spring`） |
| 主题切换 | 用户切换 Dark/Light | 全局 200ms 渐变 |
| 时间线揭示 | 用户滚动到记忆回廊时间线（REQ-1101） | 时间线节点从底部依次淡入上移（`--ease-decelerate` 400ms），连接线从顶部向下延伸 |
| 里程碑闪耀 | 里程碑卡片首次展示（REQ-1102） | 卡片从中心缩放放大+金色粒子光晕扩散（`--ease-spring` 800ms） |
| 梯度升级 | 关系梯度升级（匹配者→好友→密友）（REQ-1201） | 徽章颜色渐变过渡+轻微弹跳（`--ease-spring` 600ms） |
| 动态骨架屏 | 动态流加载中（REQ-0701） | 骨架屏从左到右流光扫过，3张卡片依次出现（`--ease-standard` 1500ms循环） |
| 分享卡片生成 | 用户点击"生成分享卡片"（REQ-1401） | 卡片从缩略图展开为完整卡片，内容逐行淡入（`--ease-decelerate` 1200ms） |

### 9.4 动效减少（Reduce Motion）

- 系统级 `prefers-reduced-motion: reduce` 时：
  - 所有转场动画缩短至 50ms
  - 禁用呼吸光晕、循环动画
  - 保留必要的状态反馈（按压、加载）
  - 危机熔断仍保留**最小**视觉提示（静态 2px `--crisis-500` 全屏边框 + 8% 红色半透明叠加，不依赖动画）

---

## 十、导航栏规范

### 10.1 Top Navigation Bar（顶部导航）

| 变体 | 高度 | 适用场景 |
|------|------|----------|
| 标准 | 44px | 主页（聊天列表） |
| 带返回 | 44px | 二级页面 |
| 带搜索 | 44px + 搜索框 36px | 搜索页 |
| 带操作 | 44px | 个人主页（更多操作） |
| 大标题 | 44px + 标题区 60px | 消息详情 |

**结构**：
```
[返回图标 24px] [标题 18px]              [操作图标 24px]
[安全边距 16px] [可选副标题 12px]         [安全边距 16px]
```

**约束**：
- 顶栏背景：`--n-0`(L) / `--n-100`(D)，磨砂透明 `backdrop-filter: blur(20px)`
- 底部分割线：1px `--n-200`
- 状态栏预留：顶部 44px（含状态栏）

### 10.2 Bottom Tab Bar（底部 Tab — 主导航）

| Tab | 图标 | 文字 | Badge |
|-----|------|------|-------|
| 聊天 | 气泡 | 聊天 | 未读数（红点） |
| 发现 | 指南针 | 发现 | 新匹配数 |
| 画像 | 人形+心 | 画像 | AI 学习提示 |
| 我的 | 人物 | 我的 | — |

**结构**：
```
高度：56px（iOS 含安全区 83px）
图标：24px
文字：11px / 16px行高
激活色：--brand-500
未激活色：--n-500
未读徽章：右上 8px 红点 + 数字
```

**约束**：
- Tab 切换使用 `IndexedStack` 保持状态
- 激活时图标填充，未激活时线性
- 文字 + 图标同时变化（不能仅图标变化）
- 至少 44×44px 触控区

### 10.3 聊天列表导航

```
+----------------------------------+
| TopNav: 聊天 (44px)        [+] |  ← 顶部：标题+发起按钮
+----------------------------------+
| 搜索框 (36px)                    |  ← 顶部搜索
+----------------------------------+
| [头像] 昵称         时间          |  ← 列表项
|         最后消息预览    未读数    |
+----------------------------------+
| ...                              |
+----------------------------------+
| TabBar (56px+安全区)            |  ← 底部Tab
+----------------------------------+
```

**特殊列表项**：
- **AI 队友入口**：固定在列表最顶部
  - 头像：渐变描边 + "AI队友" 标签
  - 最后消息："你的队友已经暖好场了..."
  - 点击进入 AI 对话
- **AI 替身破冰中**：列表项带"破冰中 🔥"角标
  - 头像：渐变描边 + "AI替身"标签
  - 最后消息预览：AI 替身最后一条（标注"🤖AI"）
  - 不可直接接管，需点击进入聊天
- **真人对话**：标准列表项
- **系统通知**：灰色文字 + 无头像（圆形单字符）

### 10.4 路由导航

| 路由 | 类型 | 转场 |
|------|------|------|
| Tab 切换 | 主导航 | 无转场（即时切换） |
| 进入二级页 | push | 从右滑入（300ms `--ease-decelerate`） |
| 返回 | pop | 向右滑出（250ms `--ease-accelerate`） |
| Modal 弹出 | present | 底部滑入（300ms `--ease-spring`） |
| 全屏 Modal | present | 从下淡入（300ms `--ease-decelerate`） |
| AI 破冰转场 | 特殊 | 见 9.3 破冰转场 |
| 危机熔断 | 特殊 | 立即覆盖（无转场，紧急性） |

### 10.5 导航可达性

- 所有导航按钮带 `aria-label`
- 焦点状态可见（2px `--brand-500` 描边）
- 支持系统级返回手势（iOS 边缘右滑、Android 返回键）
- 错误页面提供"返回首页"明确入口

---

## 十一、可访问性（Accessibility — P14伦理护栏强制）

### 11.1 触控区

- **最小触控区**：44×44pt（iOS HIG）/ 48×48dp（Material）
- **本产品统一**：44×44pt（覆盖两个平台）
- 视觉元素小于 44px 时，扩大可点击热区

### 11.2 颜色对比度

| 元素 | 对比度要求 | 验证方式 |
|------|------------|----------|
| 正文文字 | ≥ 4.5:1（WCAG AA） | 自动化检测 |
| 大标题（18px+加粗） | ≥ 3:1 | 自动化检测 |
| 按钮文字 | ≥ 4.5:1 | 自动化检测 |
| 占位符 | ≥ 3:1 | 自动化检测 |
| 品牌色文字 | 配白字 ≥ 4.5:1 | 自动化检测 |
| 危机色 | 配白字 ≥ 7:1（AAA） | 自动化检测 |
| 装饰性元素 | 无要求 | — |

**关键验证**：
- `--brand-500` #FF7A3D + #FFFFFF = 3.34:1（仅符合大标题）
- `--brand-500` + `--n-900` = 6.8:1（符合正文）
- 调整：正文 CTA 文字用 #FFFFFF + 渐变底色（保证 ≥ 4.5:1）

### 11.3 屏幕阅读器（VoiceOver / TalkBack）

| 元素 | 朗读规则 |
|------|----------|
| AI 队友消息 | "AI队友说：[内容]，[时间]" |
| AI 替身消息 | "AI替身代你说：[内容]，[时间]" |
| 真人消息（自己） | "[内容]，[时间]，已读" |
| 真人消息（对方） | "[对方昵称]说：[内容]，[时间]" |
| 系统提示 | "系统提示：[内容]" |
| 接管提示横幅 | "重要提示：你的AI队友已经暖好场，双击接管对话" |
| 熔断揭示弹窗 | "警告：对方已识别AI身份，对话已暂停" |
| 危机熔断界面 | "紧急求助：检测到危机关键词，请联系 [热线号码]" |
| 按钮 | "[按钮文字]按钮" |
| 图标按钮 | "[aria-label]按钮" |

**语义化标签**：
- 所有交互元素有 `accessibilityLabel`
- 所有装饰性元素 `isAccessibilityElement = false`
- 表单输入有 `accessibilityHint`

### 11.4 减少动效（Reduce Motion）

- 监听 `accessibilityReduceMotion` 系统设置
- 开启时：所有非必要动画关闭
- 保留：状态反馈（按压、加载）+ 危机熔断最小视觉
- 详见 9.4

### 11.5 字体缩放

- 支持系统级 Dynamic Type（iOS）/ Font Scale（Android）
- 正文最小 14px，最大缩放至 200% 时不破坏布局
- 长消息气泡在放大时自动换行，不溢出

### 11.6 焦点管理

- 键盘用户（外接键盘）Tab 顺序符合视觉顺序
- 焦点指示器：2px `--brand-500` 描边 + 4px 偏移
- 模态框打开时焦点自动落入内部
- 模态框关闭时焦点返回触发元素

### 11.7 自动化无障碍检测

- CI 流水线集成 `axe-core` 检测
- L3 视觉门禁检查项之一
- 不通过视为视觉门禁不通过

---

## 十二、设计交付物

### 12.1 Figma 文件结构

```
duiyou Design System v1.0
├── 🎨 Cover                  封面 + 版本信息
├── 📐 Foundations            基础规范（颜色/字体/间距/圆角）
├── 🌗 Themes                 Light / Dark
├── 🧩 Components             组件库（带Variant）
├── 📱 Screens
│   ├── Onboarding           引导流程
│   ├── Chat List            聊天列表
│   ├── Chat Detail          聊天详情
│   ├── Match                匹配
│   ├── Persona              人格画像
│   └── Settings             设置
├── 🔄 Flows                  交互流（破冰/握手/熔断/危机）
├── ♿ A11y Audit             无障碍审计
└── 📋 Change Log            变更日志
```

### 12.2 命名规范

- 页面：`PageName / ScreenName / VariantName`
- 组件：`Category / ComponentName / State / Size`
- 图层：英文 PascalCase（`BtnPrimaryDefault`）
- 变量：`--category-purpose-variant`

---

## 十三、设计Token 同步机制

- Figma Variables → Style Dictionary → Flutter ThemeData / iOS Color Asset / Android XML
- 单一真源（Source of Truth）= Figma Variables
- 任何颜色/间距/圆角变更必须先在 Figma 更新，然后同步到代码
- 版本号：v1.0.0（Semantic Versioning）
  - 主版本：不兼容变更（如删Token）
  - 次版本：新增Token
  - 修订号：调整值

---

## 十四、版本管理

| 版本 | 日期 | 主要变更 |
|------|------|----------|
| v1.0.0 | 2026-06-28 | 初始版本（阶段③产出） |
| v1.0.0-r1 | 2026-06-28 | 扩展：新增5个色彩Token+12个组件+6个页面布局+5个动效，覆盖动态/个人主页/记忆回廊/关系管家/通知/增长6个模块 |
| v1.0.1 | 2026-06-28 | PATCH：修复13项视觉审查中等问题（危机色Dark值/关系渐变Dark值/brand-50 Dark/Button Loading重构为状态/hover态补充/FAB规范/FeedPage最大宽度/Chat输入框圆角/Reduce Motion危机最小视觉/排序Toggle/真人消息Dark描边/typo修正） |

---

*门禁：design-system.md 完整 → 进入 chat-first-interaction.md 编写*
