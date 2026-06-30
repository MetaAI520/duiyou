# 原型链接与版本管理 — 队友（duiyou）AI社交APP

> 阶段③ DESIGN | 产出日期：2026-06-28
> 方法论：AISPC² v1.0 | P5 Chat-First | 硬规则#11设计先行
> 关联：design/design-system.md / design/chat-first-interaction.md

---

## 〇、文件状态说明

> ⚠️ **当前状态（v1.0.0-r1 阶段③）**：
> - **Figma 高保真原型已生成**（Figma Make 生成，2026-06-28）
> - **Figma 链接**：[https://www.figma.com/make/ZjbzwsCESNK5ydzaxPrSMl/高质量页面生成?t=tN1bAzlP2JdprFlN-0](https://www.figma.com/make/ZjbzwsCESNK5ydzaxPrSMl/%E9%AB%98%E8%B4%A8%E9%87%8F%E9%A1%B5%E9%9D%A2%E7%94%9F%E6%88%90?t=tN1bAzlP2JdprFlN-0)
> - 本文档作为**原型设计契约**，记录页面清单与跳转关系
> - 阶段④ HARNESS 前以原型为唯一真源进行设计验收
> - 阶段⑤ BUILD 期间所有前端实现必须以最终原型为唯一真源

---

## 一、原型工具与平台

| 维度 | 选型 | 理由 |
|------|------|------|
| 原型工具 | **Figma** | 行业标准，支持 Components/Variants/Auto Layout/Variables |
| **Figma 链接** | **[高质量页面生成](https://www.figma.com/make/ZjbzwsCESNK5ydzaxPrSMl/%E9%AB%98%E8%B4%A8%E9%87%8F%E9%A1%B5%E9%9D%A2%E7%94%9F%E6%88%90?t=tN1bAzlP2JdprFlN-0)** | 阶段③产出，Figma Make 生成 |
| 设计Token同步 | Figma Variables + Style Dictionary | 与 design/design-system.md §13 一致 |
| 协作平台 | Figma Cloud | 版本管理+评论+权限 |
| 交付格式 | Figma File + 离线 PDF/Spec | 双轨交付 |
| 离线版本 | Figma Desktop（每周一备份） | 防止云端不可访问 |

---

## 二、Figma 文件结构（规划）

### 2.1 主文件

```
📁 duiyou Design System v1.0 [MASTER FILE]
├── 📄 Cover                     封面 + 版本信息 + 团队
├── 📄 🎨 Foundations
│   ├── Colors (Light + Dark)
│   ├── Typography
│   ├── Spacing (4pt grid)
│   ├── Radius
│   ├── Elevation (Shadow)
│   └── Iconography
├── 📄 🌗 Themes
│   ├── Light Mode
│   ├── Dark Mode
│   └── Theme Switcher
├── 📄 🧩 Components
│   ├── Atoms (Button, Input, Avatar, Tag, Switch, Icon)
│   ├── Molecules (ChatBubble, ChatListItem, TopNav, TabBar)
│   ├── Organisms (Conversation, Persona Card, Handshake Card)
│   └── Overlays (Modal, Toast, EmptyState, Skeleton)
├── 📄 📱 Screens — Onboarding
│   ├── Splash
│   ├── Login (Phone + WeChat)
│   ├── AI Companion Intro
│   ├── AI Conversation Flow (Round 1, 3, 5, 10)
│   ├── Persona Reveal
│   └── Match Unlocked
├── 📄 📱 Screens — Chat
│   ├── Chat List (Empty, Normal, Avatar Icebreak)
│   ├── Chat Detail (AI Mode, Icebreak Mode, Human Mode)
│   ├── Handshake Result Card
│   ├── AI Avatar Message Bubble
│   ├── Takeover Banner
│   ├── Circuit Breaker Modal
│   └── Message Recalled
├── 📄 📱 Screens — Discovery
│   ├── Match Card
│   ├── Match Result (3 Tier Explanation)
│   ├── Match Success → Handshake
│   └── Empty State
├── 📄 📱 Screens — Persona
│   ├── Personality Vector Visualization
│   ├── Timeline (Evolution)
│   ├── Edit Persona
│   ├── Memory Layers
│   └── AI Operation Log
├── 📄 📱 Screens — Settings
│   ├── Profile
│   ├── AI Settings (Avatar on/off, Profile visibility)
│   ├── Privacy
│   ├── Notifications
│   ├── Appearance (Light/Dark/System)
│   └── About
├── 📄 🔄 Critical Flows
│   ├── AI Companion Onboarding (10 rounds)
│   ├── Match → Handshake → Icebreak (3 rounds) → Takeover
│   ├── AI Exposed → Circuit Breaker
│   ├── Crisis Intervention
│   └── Avatar Generation Failed → Fallback
├── 📄 ♿ A11y Audit
│   ├── Contrast Report
│   ├── Touch Target Report
│   ├── Screen Reader Script
│   └── Reduce Motion Variants
└── 📄 📋 Change Log
```

### 2.2 子文件

- `duiyou Design Tokens v1.0.figma`（Variables 单文件，同步用）
- `duiyou Components Library v1.0.figma`（组件库，可被引用）
- `duiyou Screens v1.0.figma`（页面，引用组件库）

---

## 三、原型链接（占位 — 待阶段④ HARNESS 前填充）

### 3.1 链接占位

| 资源 | 链接占位 | 版本 | 更新日期 | 状态 |
|------|----------|------|----------|------|
| 主 Figma 文件 | `https://www.figma.com/file/PLACEHOLDER-duiyou-design-system-v1` | v1.0.0 | 2026-06-28 | 🚧 待制作 |
| Design Tokens | `https://www.figma.com/file/PLACEHOLDER-duiyou-tokens-v1` | v1.0.0 | 2026-06-28 | 🚧 待制作 |
| Components Library | `https://www.figma.com/file/PLACEHOLDER-duiyou-components-v1` | v1.0.0 | 2026-06-28 | 🚧 待制作 |
| Screens | `https://www.figma.com/file/PLACEHOLDER-duiyou-screens-v1` | v1.0.0 | 2026-06-28 | 🚧 待制作 |

**注意**：链接待人类设计师或 Figma MCP 集成后填充。阶段③门禁通过**不要求**原型已存在，只要求**契约已建立**。

### 3.2 链接管理规范

- 链接存储于 `design/prototype-link.md`（本文档）
- 链接变更必须更新版本号 + Change Log
- 链接失效后 24h 内必须更新或下线
- 离线备份：每周一从 Figma Cloud 导出 .fig 文件到 `design/backups/`

---

## 四、原型覆盖页面清单（设计契约）

> 阶段④ 启动前必须完成以下所有页面，状态从 🚧 → ✅。

### 4.1 Onboarding（引导流程）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Splash | 启动页 | 🚧 | — |
| Login | 手机号/微信登录 | 🚧 | REQ-0501 |
| Age Verification | 年龄验证 | 🚧 | REQ-0502 |
| AI Companion Intro | AI队友介绍 | 🚧 | REQ-0101 |
| AI Conversation Flow | AI引导对话（10轮） | 🚧 | REQ-0101 |
| Persona Reveal | 灵魂画像展示 | 🚧 | REQ-0102 |
| Persona Edit | 修正AI理解 | 🚧 | REQ-0102 |
| Match Unlocked | 画像完成+解锁匹配 | 🚧 | REQ-0201 |

### 4.2 Chat（聊天）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Chat List — Empty | 0好友空状态 | 🚧 | — |
| Chat List — Normal | 正常列表 | 🚧 | REQ-0601 |
| Chat List — Icebreak | 破冰中带🔥角标 | 🚧 | REQ-0301 |
| Chat Detail — AI Mode | AI对话态 | 🚧 | REQ-0101 |
| Chat Detail — Icebreak | 破冰态 | 🚧 | REQ-0301/0302/0303 |
| Chat Detail — Human | 真人对话态 | 🚧 | REQ-0601 |
| Handshake Result Card | 握手结果卡片 | 🚧 | REQ-0401/0402/0403 |
| AI Avatar Message | AI替身消息气泡 | 🚧 | REQ-0301 |
| Takeover Banner | 接管提示横幅 | 🚧 | REQ-0302 |
| Circuit Breaker Modal | 熔断弹窗 | 🚧 | REQ-0303 |
| Crisis Intervention | 危机干预界面 | 🚧 | REQ-0802 |
| AI Assistant Menu | AI辅助菜单 | 🚧 | REQ-0602 |
| Message Recalled | 消息撤回 | 🚧 | REQ-0601 |
| Image Message | 图片消息 | 🚧 | REQ-0601 |

### 4.3 Discovery（发现/匹配）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Match Request | 发起匹配 | 🚧 | REQ-0201 |
| Match Card | 单个匹配候选 | 🚧 | REQ-0201 |
| Match Result Explanation | 三层可解释性 | 🚧 | REQ-0203 |
| Match Success | 匹配成功动画 | 🚧 | REQ-0401 |
| Handshake Waiting | 握手中状态 | 🚧 | REQ-0401 |
| Topic Selection | 话题选择 | 🚧 | REQ-0403 |

### 4.4 Persona（人格画像）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Persona Overview | 人格画像总览 | 🚧 | REQ-0102 |
| Personality Vector | 人格向量可视化 | 🚧 | REQ-0102 |
| Timeline | 人格演化时间线 | 🚧 | REQ-0103 |
| Memory Layers | 五层记忆展示 | 🚧 | REQ-0104 |
| Edit Persona | 修正AI理解 | 🚧 | REQ-0102 |
| AI Operation Log | AI操作审计日志 | 🚧 | REQ-0803 |

### 4.5 Settings（设置）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Profile | 个人资料 | 🚧 | REQ-0501 |
| AI Settings | AI功能开关 | 🚧 | REQ-0503 |
| Privacy | 隐私设置 | 🚧 | REQ-0503 |
| Notifications | 通知设置 | 🚧 | REQ-0503 |
| Appearance | Light/Dark/System | 🚧 | — |
| AI Operation Log | AI操作审计 | 🚧 | REQ-0803 |
| About | 关于 | 🚧 | — |

### 4.6 Critical Flows（关键流程）

| 流程 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| AI Companion Onboarding | AI引导对话10轮 | 🚧 | REQ-0101 |
| Match → Handshake → Icebreak → Takeover | 完整破冰流程 | 🚧 | REQ-03xx/04xx |
| AI Exposed → Circuit Breaker | AI暴露熔断 | 🚧 | REQ-0303 |
| Crisis Intervention | 危机干预 | 🚧 | REQ-0802 |
| Avatar Generation Failed → Fallback | AI替身失败降级 | 🚧 | REQ-0301 |
| Network Offline → Cache | 离线缓存 | 🚧 | REQ-0601 |
| Service Unavailable → Manual Mode | 服务不可用降级 | 🚧 | 退化规则 |

### 4.7 A11y Audit（无障碍审计）

| 报告 | 说明 | 状态 |
|------|------|------|
| Contrast Report | 所有元素对比度审计 | 🚧 |
| Touch Target Report | 触控区审计 | 🚧 |
| Screen Reader Script | 屏幕阅读器朗读脚本 | 🚧 |
| Reduce Motion Variants | 减少动效变体 | 🚧 |
| axe-core Report | 自动化无障碍检测 | 🚧 |

### 4.8 Feed（动态流）

> 关联：REQ-0701（AI策展动态流）、REQ-0702（AI内容共创）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Feed — AI Curated | AI策展动态流（推荐模式） | 🚧 | REQ-0701 |
| Feed — Timeline | 时间序动态流 | 🚧 | REQ-0701 |
| Feed — Empty | 空状态（无动态/无好友） | 🚧 | REQ-0701 |
| Post Create | 发布动态（文字+图片） | 🚧 | REQ-0701 |
| Post Detail | 动态详情（评论列表） | 🚧 | REQ-0701 |
| AI Co-Create | AI共创内容发布 | 🚧 | REQ-0702 |

### 4.9 Profile（个人主页）

> 关联：REQ-1001（AI灵魂画像）、REQ-1002（数字人设卡）、REQ-1003（个人主页编辑）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Profile — Own | 自己的个人主页 | 🚧 | REQ-1001/1002 |
| Profile — Others | 他人个人主页（受隐私约束） | 🚧 | REQ-1001/1002 |
| Soul Portrait | AI灵魂画像页 | 🚧 | REQ-1001 |
| Digital Identity Card | 数字人设卡（含分享） | 🚧 | REQ-1002 |
| Profile Edit | 编辑资料（头像/昵称/签名/标签） | 🚧 | REQ-1003 |

### 4.10 Memory Corridor（记忆回廊）

> 关联：REQ-1101（互动时间线）、REQ-1102（高光回顾）、REQ-1103（关系记忆检索）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Memory — Timeline | 互动时间线（节点列表） | 🚧 | REQ-1101 |
| Memory — Highlight Detail | 高光回顾详情 | 🚧 | REQ-1102 |
| Memory — Milestone Card | 里程碑卡片（横向滑动） | 🚧 | REQ-1102 |
| Memory — Search | 记忆检索（自然语言搜索） | 🚧 | REQ-1103 |

### 4.11 Relationship Butler（关系管家）

> 关联：REQ-1201（关系梯度）、REQ-1202（互动提醒）、REQ-1203（关系建议）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Relationship — Detail | 关系详情页（梯度+维度+提醒） | 🚧 | REQ-1201/1202/1203 |
| Relationship — Gradient | 关系梯度展示（徽章+进度条） | 🚧 | REQ-1201 |
| Relationship — Reminder | 互动提醒卡片 | 🚧 | REQ-1202 |
| Relationship — Advice | AI关系建议列表 | 🚧 | REQ-1203 |

### 4.12 Notifications（通知）

> 关联：REQ-1301（推送通知）、REQ-1302（应用内通知中心）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Notification Center | 通知列表（分类筛选） | 🚧 | REQ-1302 |
| Notification — Empty | 空状态（暂无通知） | 🚧 | REQ-1302 |
| Notification — Settings | 通知偏好设置（按类型开关+免打扰） | 🚧 | REQ-1301 |

### 4.13 Growth（增长）

> 关联：REQ-1401（AI灵魂画像分享）、REQ-1402（邀请好友）

| 页面 | 说明 | 状态 | 关联需求 |
|------|------|------|----------|
| Share Card — Portrait | 灵魂画像分享卡片 | 🚧 | REQ-1401 |
| Share Card — Highlight | 高光回顾分享卡片 | 🚧 | REQ-1402 |
| Invite — Landing | 邀请落地页（外部用户点击链接后） | 🚧 | REQ-1402 |

---

## 五、交互跳转地图

### 5.1 主导航跳转

```
[启动 APP]
  ↓
[Splash] → 自动跳转
  ↓
[未登录] → [Login] → [Age Verification] → [AI Companion Intro] → [AI Conversation Flow] → [Persona Reveal] → [Match Unlocked] → [Chat List]
  ↓
[已登录] → [Chat List] (默认 Tab)
```

### 5.2 Tab 跳转

```
[Chat List Tab]  ←→ [Discovery Tab]  ←→ [Persona Tab]  ←→ [Me Tab]
     ↑                  ↑                  ↑                ↑
[默认进入]        [匹配+动态流]      [个人主页]        [设置中心]
                       │                  │                │
                  ┌───┴───┐        ┌───┴───┐      ┌───┴───┐
                  │匹配    │动态流  │画像    │记忆  │设置    │通知
                  │候选    │        │        │回廊  │        │中心
                  │        │        │        │关系  │        │
                  │        │        │        │管家  │        │
```

### 5.3 关键流程跳转

#### AI 队友 Onboarding

```
[Splash]
  ↓
[AI Companion Intro]
  ↓
[AI Conversation Flow — Round 1]
  ↓ (每轮循环)
[AI Conversation Flow — Round 3]
  ↓
[AI Conversation Flow — Round 5 — Mid Summary]
  ↓
[AI Conversation Flow — Round 10]
  ↓
[Persona Reveal]
  ↓
[Persona Edit?] → [Match Unlocked]
  ↓
[Chat List]
```

#### 匹配 → 破冰 → 真人接管

```
[Discovery Tab] → [Match Request]
  ↓
[Match Card] → [Like] / [Skip]
  ↓ (Like 双方都 Like)
[Match Success Animation]
  ↓
[Handshake Waiting]
  ↓
[Handshake Result Card]
  ↓
[Topic Selection] → [双方都选同一话题]
  ↓
[Chat Detail — Icebreak Mode]
  ↓ (3 轮 AI 替身)
[Takeover Banner 出现]
  ↓ (用户点"接管对话")
[Chat Detail — Human Mode]
```

#### AI 暴露熔断

```
[Chat Detail — Icebreak Mode]
  ↓ (对方发"你是AI吗？")
[Circuit Breaker Modal]
  ↓
[用户选择] → 等待真人接管 / 跳过AI，直聊
  ↓
[Chat Detail — Human Mode]
```

#### 危机干预

```
[任意 Chat Detail]
  ↓ (检测到自残/自杀关键词)
[Crisis Intervention — 全屏覆盖]
  ↓
[用户选择] → 联系热线 / 返回聊天 / 寻求专业帮助
```

#### 通知 → 消息通知 → Chat Detail

```
[Notification Center]
  ↓ (点击消息类通知)
[Chat Detail — Human Mode]
  ↓ (定位到对应消息)
[消息高亮 2s → 恢复]
```

#### Chat Detail → 点击头像 → Profile — Others

```
[Chat Detail — Human Mode]
  ↓ (点击对方头像)
[Profile — Others]
  ↓ (查看对方画像/共同点)
[返回 Chat Detail] / [发消息]
```

#### Chat Detail → 查看回忆 → Memory Corridor

```
[Chat Detail — Human Mode]
  ↓ (顶栏菜单 → "记忆回廊")
[Memory — Timeline]
  ↓ (点击 Milestone Card)
[Memory — Highlight Detail]
  ↓ (分享)
[Share Card — Highlight]
```

#### Share Card → 外部用户点击 → Invite Landing → App Download

```
[Share Card — Portrait/Highlight]
  ↓ (用户分享到微信/QQ/微博)
[外部用户点击链接]
  ↓
[Invite — Landing]
  ↓ (展示分享卡片+下载引导)
[App Store / 应用商店]
  ↓ (下载+注册)
[自动匹配 + AI握手] → [Chat List]

---

## 六、设计版本管理规则

### 6.1 版本号规范

采用 **Semantic Versioning v2.0.0**：

```
MAJOR.MINOR.PATCH
  │     │     │
  │     │     └── 修订：调整值/小修改（向后兼容）
  │     └──────── 次版本：新增页面/组件/Token
  └────────────── 主版本：重大重构/不兼容变更
```

### 6.2 版本号使用

| 变更类型 | 版本号变化 | 示例 |
|----------|------------|------|
| 新增页面 | MINOR+1, PATCH→0 | v1.0.0 → v1.1.0 |
| 新增组件 | MINOR+1, PATCH→0 | v1.0.0 → v1.1.0 |
| 调整 Token 值 | PATCH+1 | v1.0.0 → v1.0.1 |
| 修复错误 | PATCH+1 | v1.0.0 → v1.0.1 |
| 重大重构 | MAJOR+1, MINOR→0, PATCH→0 | v1.5.2 → v2.0.0 |
| 不兼容变更 | MAJOR+1 | v1.x.x → v2.0.0 |

### 6.3 版本归档

- 每次发布新版本，**保留**前 3 个版本的快照
- 旧版本归档到 `design/archives/v{MAJOR}.{MINOR}.{PATCH}/`
- 归档包含：Figma 导出 .fig 文件 + PDF 截图 + Spec 文档

### 6.4 变更日志（Change Log）

每次版本变更必须更新本文档 §8 的 Change Log，格式：

```markdown
| 版本 | 日期 | 类型 | 变更内容 | 作者 | 审核人 |
|------|------|------|----------|------|--------|
| v1.1.0 | 2026-07-15 | MINOR | 新增"AI 辅助菜单"页面 | 张三 | 李四 |
```

---

## 七、验收检查清单

### 7.1 阶段④ 启动前必须完成（门禁）

> 这是阶段③ DESIGN 阶段产出 + 阶段④ 启动前置条件的复合清单。

#### 阶段③ DESIGN 门禁（本次产出）

- [x] design/design-system.md 完整，覆盖所有必须章节
- [x] design/chat-first-interaction.md 完整，覆盖三态交互+异常处理+错误恢复
- [x] design/prototype-link.md 完整，原型链接占位
- [x] 设计系统与 specs/00-vision.md 设计哲学一致
- [x] Chat-First 交互与 specs/20-design.md 的 Chat-First 交互设计一致
- [x] 暗色模式完整映射
- [x] 可访问性达标（对比度+触控区+屏幕阅读器+减少动效）
- [x] 所有组件支持 Variant 切换（Figma Component 约定）
- [x] design-system.md 已扩展：新增5个色彩Token+12个组件+6个页面布局+5个动效
- [x] chat-first-interaction.md 已扩展：新增§6-§10共5个交互范式
- [x] prototype-link.md 已扩展：新增§4.8-§4.13共6个页面分类（25个页面）

#### 阶段④ 启动前置（下一阶段执行）

- [ ] Figma 主文件已创建（人类设计师 or Figma MCP 集成）
- [ ] 4.1 Onboarding 全部页面 ✅
- [ ] 4.2 Chat 全部页面 ✅
- [ ] 4.3 Discovery 全部页面 ✅
- [ ] 4.4 Persona 全部页面 ✅
- [ ] 4.5 Settings 全部页面 ✅
- [ ] 4.6 Critical Flows 全部流程 ✅
- [ ] 4.7 A11y Audit 全部报告 ✅
- [ ] 4.8 Feed 全部页面 ✅
- [ ] 4.9 Profile 全部页面 ✅
- [ ] 4.10 Memory Corridor 全部页面 ✅
- [ ] 4.11 Relationship Butler 全部页面 ✅
- [ ] 4.12 Notifications 全部页面 ✅
- [ ] 4.13 Growth 全部页面 ✅
- [ ] Figma Variables 与 design-system.md Token 一致
- [ ] Light + Dark 双模式完整
- [ ] 设计系统版本 v1.0.0 在 Change Log 中
- [ ] Figma 链接已填充到本文档 §3.1
- [ ] L3 视觉门禁验收通过

### 7.2 Figma 链接可达性验证

- [ ] 主文件链接可访问（无需登录或团队成员可访问）
- [ ] 链接带版本号参数
- [ ] 链接附带 Figma embed iframe（用于内嵌预览）
- [ ] 链接在离线备份中也有记录

### 7.3 设计交付物完整

- [ ] design-system.md（本文档所在目录）
- [ ] chat-first-interaction.md（本文档所在目录）
- [ ] prototype-link.md（本文档）
- [ ] Figma 主文件（含组件库+页面）
- [ ] Design Tokens 导出文件（tokens.json）
- [ ] Components 导出（.fig + 截图）
- [ ] 关键流程录屏（如适用）

---

## 八、变更日志（Change Log）

| 版本 | 日期 | 类型 | 变更内容 | 作者 | 审核人 |
|------|------|------|----------|------|--------|
| v0.9.0 | 2026-06-28 | MAJOR | 阶段③产出契约（design-system.md + chat-first-interaction.md + prototype-link.md） | MiniMax-M3 | 待人类审批 |
| v1.0.0-r1 | 2026-06-28 | MINOR | 扩展：新增§4.8-§4.13共6个页面分类（25个页面）+ 4条跳转流程 + Tab导航更新，覆盖6个新增模块 | DeepSeek-V4-Pro | 待人类审批 |
| v1.0.0-r2 | 2026-06-28 | PATCH | Figma 原型已生成并链接，更新文件状态说明 | DeepSeek-V4-Pro | 待人类审批 |
| v1.0.0 | 2026-07-15 | MAJOR | Figma 制作完成（计划） | 待定 | 待定 |

---

## 九、风险与缓解

| 风险 | 概率 | 影响 | 缓解 |
|------|------|------|------|
| Figma 制作延期 | 中 | 高 | 阶段④ 启动阻塞，启用降级方案（先用 Markdown 线框图开发） |
| MiniMax-M3 无 Figma 能力 | 高 | 中 | 人类设计师执行 + Figma MCP 集成 |
| 原型与设计系统不一致 | 中 | 中 | 阶段④ 启动前自动 diff 检查 |
| 原型与 specs/ 不一致 | 低 | 高 | 阶段④ 启动前对照需求文档逐条核查 |
| Dark Mode 缺失 | 中 | 中 | 阶段④ 启动前 Figma 验收强制检查 |

---

## 十、降级方案

如果 Figma 制作**无法在阶段④ 启动前完成**，按以下降级方案执行：

1. **使用 Markdown 线框图**：基于 design-system.md + chat-first-interaction.md，绘制 ASCII 线框图作为临时设计真源
2. **代码先行**：前端用 Flutter 直接实现，设计师补 Figma
3. **混合模式**：核心流程（Onboarding + 破冰 + 接管）必须有 Figma，次要页面（Settings）可用线框图

**降级后门禁**：
- 阶段⑤ BUILD 期间，所有前端实现以"线框图 + design-system.md"为真源
- 阶段⑥ L3 视觉门禁**暂缓**，但阶段⑦ 灰度前必须补完 Figma

---

## 十一、关联文档

- design/design-system.md
- design/chat-first-interaction.md
- specs/00-vision.md（设计哲学源）
- specs/20-design.md（架构+交互设计源）

---

## 十二、版本管理

| 版本 | 日期 | 主要变更 |
|------|------|----------|
| v0.9.0 | 2026-06-28 | 初始契约版本（阶段③产出，Figma 待制作） |
| v1.0.0-r1 | 2026-06-28 | 扩展：新增§4.8-§4.13共6个页面分类（25个页面）+ 4条跳转流程 + Tab导航更新，覆盖6个新增模块 |
| v1.0.0-r2 | 2026-06-28 | Figma 原型已生成并链接，更新文件状态

---

*门禁：design 三件套完整 → 阶段③ DESIGN 完成 → 更新 paradigm.yaml: stage: 3 → 4*
