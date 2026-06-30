# 设计规格 — 队友（duiyou）AI社交APP

> 阶段② SPECIFY | 产出日期：2026-06-27
> 方法论：AISPC² v1.0 | P5 Chat-First | P8 研发/运行时模型分离

---

## 一、系统架构总览

```
┌──────────────────────────────────────────────────────────────┐
│                        客户端层                               │
│  ┌──────────────────────────────────────────────────────┐   │
│  │              Flutter App (iOS/Android)                 │   │
│  │  ┌─────────┐ ┌──────────┐ ┌──────────┐ ┌──────────┐ │   │
│  │  │ 聊天界面 │ │ 匹配界面  │ │ 人格画像 │ │ 设置中心 │ │   │
│  │  │(Chat-   │ │(Match)   │ │(Persona) │ │(Settings)│ │   │
│  │  │ First)  │ │          │ │          │ │          │ │   │
│  │  └─────────┘ └──────────┘ └──────────┘ └──────────┘ │   │
│  │  ┌──────────────────────────────────────────────┐   │   │
│  │  │         端侧AI (MediaPipe/MNN)                │   │   │
│  │  │   轻量人格推理 | 实时情感分析 | 本地缓存       │   │   │
│  │  └──────────────────────────────────────────────┘   │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
                              │
                    HTTPS/WSS (TLS 1.3)
                              │
┌──────────────────────────────────────────────────────────────┐
│                        API网关层                              │
│  ┌──────────────────────────────────────────────────────┐   │
│  │           APISIX (认证/限流/路由/熔断)                 │   │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────────────────┐ │   │
│  │  │ JWT认证  │ │ 多级限流 │ │ AI请求路由(模型路由器) │ │   │
│  │  └──────────┘ └──────────┘ └──────────────────────┘ │   │
│  └──────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────┘
                              │
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
┌──────────────┐  ┌──────────────────┐  ┌──────────────┐
│  业务服务层   │  │   AI中台层(独立)  │  │  基础设施层   │
│              │  │                  │  │              │
│ ┌──────────┐ │  │ ┌──────────────┐ │  │ ┌──────────┐ │
│ │ 用户服务 │ │  │ │ 人格引擎服务  │ │  │ │ PostgreSQL│ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ ├──────────┤ │
│ │ 匹配服务 │ │  │ │ 匹配AI服务   │ │  │ │ Redis    │ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ ├──────────┤ │
│ │ 聊天服务 │ │  │ │ Agent服务    │ │  │ │ Milvus   │ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ ├──────────┤ │
│ │ 关系服务 │ │  │ │ 安全网关     │ │  │ │ Kafka    │ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ ├──────────┤ │
│ │ 动态服务 │ │  │ │ 模型路由器   │ │  │ │ MinIO    │ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ ├──────────┤ │
│ │ 主页服务 │ │  │ │ 记忆Agent    │ │  │ │ Neo4j    │ │
│ │(Go)     │ │  │ │ (Python)     │ │  │ │          │ │
│ ├──────────┤ │  │ ├──────────────┤ │  │ └──────────┘ │
│ │ 通知服务 │ │  │ │ 关系Agent    │ │  │              │
│ │(Go)     │ │  │ │ (Python)     │ │  │              │
│ ├──────────┤ │  │ ├──────────────┤ │  │              │
│ │ 增长服务 │ │  │ │ 共创Agent    │ │  │              │
│ │(Go)     │ │  │ │ (Python)     │ │  │              │
│ └──────────┘ │  │ └──────────────┘ │  │              │
└──────────────┘  └──────────────────┘  └──────────────┘
```

**关键架构决策**：
- AI中台层与业务服务层物理解耦（P10硬解耦），AI故障不影响基础聊天
- Agent不作为微服务部署在K8s，独立沙箱运行（硬规则#13）
- 模型路由器按场景调度最优国产大模型（P8运行时模型分离）

---

## 二、Chat-First交互设计（P5强制）

### 2.1 核心交互范式

```
主入口 = 聊天列表（Chat-First）
         │
         ├── 顶部：AI队友入口（始终可见）
         │    └── 点击进入与AI队友对话
         │
         ├── 中部：聊天列表（真人+AI队友对话混合）
         │    └── 每条对话显示：头像、昵称、最后消息、时间
         │
         └── 底部Tab：
              ├── 聊天（当前，默认）
              ├── 发现（匹配+动态）
              ├── 画像（AI灵魂画像）
              └── 我的（设置）
```

### 2.2 三态交互模式

| 状态 | 交互模式 | 触发条件 |
|------|----------|----------|
| **AI对话态** | 用户↔AI队友 | 冷启动(0好友)、主动点击AI队友 |
| **破冰态** | AI替身↔对方 | 匹配成功后，AI替身代理破冰(≤3轮) |
| **真人对话态** | 用户↔用户 | 破冰完成后真人接管，或直接真人匹配 |

### 2.3 破冰态UI设计

```
┌──────────────────────────────────┐
│  [对方头像]  对方昵称             │
│  ─────────────────────────────── │
│                                  │
│  [AI握手结果卡片]                │
│  ┌────────────────────────────┐ │
│  │ 🔗 共同话题                 │ │
│  │ 📍 诺兰新片《XXX》          │ │
│  │ 📍 周末露营好去处           │ │
│  │ 📍 最近在学吉他             │ │
│  │                            │ │
│  │ 💡 对方画像                 │ │
│  │ "她喜欢周末窝在沙发看老电影  │ │
│  │  对诺兰有一套自己的见解..."  │ │
│  └────────────────────────────┘ │
│                                  │
│  [AI替身消息] (你)  "哈哈你也   │
│  看诺兰啊，他的新片结局..."     │
│                                  │
│  [对方消息]  "是啊，那个结局    │
│  真的让人想了好几天..."         │
│                                  │
│  ┌────────────────────────────┐ │
│  │ ⚡ 你的队友已经暖好场了，   │ │
│  │    该你上场了！  [接管]     │ │
│  └────────────────────────────┘ │
│                                  │
│  [输入框]                        │
└──────────────────────────────────┘
```

---

## 三、API契约

### 3.1 通用规范

- 协议：HTTPS + WSS（WebSocket用于实时消息）
- 认证：JWT Bearer Token
- 幂等：写操作必须携带 `Idempotency-Key` 头（硬规则#45）
- 版本：`/api/v1/`
- 错误格式：
```json
{
  "code": "MATCH_POOL_EMPTY",
  "message": "当前匹配池为空",
  "detail": "附近暂无符合条件的新用户",
  "recovery_hint": "尝试扩大搜索范围或稍后再试",
  "request_id": "req_abc123"
}
```

### 3.2 核心API

#### AI人格

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/onboarding/start` | 开始AI引导对话 |
| POST | `/api/v1/onboarding/message` | 发送引导对话消息 |
| GET | `/api/v1/persona` | 获取当前人格向量 |
| PUT | `/api/v1/persona` | 修正AI人格理解 |
| GET | `/api/v1/persona/timeline` | 获取人格演化时间线 |
| GET | `/api/v1/memory/recall` | 检索记忆（query参数） |
| DELETE | `/api/v1/memory` | 删除指定记忆 |

#### 智能匹配

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/match/request` | 发起匹配请求 |
| GET | `/api/v1/match/candidates` | 获取匹配候选列表 |
| POST | `/api/v1/match/:id/like` | 喜欢某个匹配 |
| POST | `/api/v1/match/:id/skip` | 跳过某个匹配 |
| GET | `/api/v1/match/:id/explain` | 获取匹配可解释性报告 |

#### AI握手+替身

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/handshake/start` | 双方AI握手 |
| GET | `/api/v1/handshake/:id/result` | 获取握手结果（话题+画像） |
| POST | `/api/v1/avatar/send` | AI替身发送破冰消息 |
| POST | `/api/v1/avatar/takeover` | 真人接管 |
| PUT | `/api/v1/avatar/settings` | 配置AI替身开关 |

#### 聊天

| 方法 | 路径 | 说明 |
|------|------|------|
| WSS | `/api/v1/ws/chat` | WebSocket实时聊天 |
| POST | `/api/v1/messages` | 发送消息（HTTP兜底） |
| GET | `/api/v1/conversations` | 获取会话列表 |
| DELETE | `/api/v1/messages/:id` | 撤回消息（2min内） |

#### 个人主页

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/profile/:uid` | 获取用户个人主页 |
| GET | `/api/v1/profile/portrait` | 获取自己的AI灵魂画像 |
| PUT | `/api/v1/profile` | 编辑个人主页（昵称/签名/标签） |
| PUT | `/api/v1/profile/portrait/visibility` | 设置灵魂画像可见性 |
| POST | `/api/v1/profile/portrait/share` | 生成灵魂画像分享卡片 |

#### 记忆回廊

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/memory-corridor/:uid` | 获取与某用户的互动时间线 |
| GET | `/api/v1/memory-corridor/:uid/highlights` | 获取高光回顾列表 |
| POST | `/api/v1/memory-corridor/:uid/highlights/:id/share` | 分享高光回顾卡片 |
| GET | `/api/v1/memory-corridor/search` | 关系记忆检索（q=查询文本） |

#### 关系管家

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/relationship/:uid` | 获取与某用户的关系详情 |
| GET | `/api/v1/relationship/:uid/gradient` | 获取关系梯度 |
| PUT | `/api/v1/relationship/:uid/gradient` | 手动调整关系梯度 |
| GET | `/api/v1/relationship/:uid/advice` | 获取AI关系建议 |
| PUT | `/api/v1/relationship/reminder/settings` | 配置互动提醒偏好 |

#### 通知

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/api/v1/notifications` | 获取通知列表（支持分类筛选） |
| PUT | `/api/v1/notifications/:id/read` | 标记已读 |
| PUT | `/api/v1/notifications/read-all` | 全部已读 |
| GET | `/api/v1/notifications/settings` | 获取通知偏好 |
| PUT | `/api/v1/notifications/settings` | 更新通知偏好（按类型开关+免打扰） |
| POST | `/api/v1/notifications/register-push-token` | 注册设备推送Token |

#### 增长

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | `/api/v1/invite/create` | 创建邀请链接 |
| GET | `/api/v1/invite/:code` | 获取邀请信息（被邀请人查看） |
| POST | `/api/v1/invite/:code/accept` | 接受邀请（注册完成时调用） |
| GET | `/api/v1/invite/stats` | 获取邀请统计 |

---

## 四、数据模型

### 4.1 核心实体

```yaml
User:
  id: UUID
  phone: string (hashed)
  nickname: string
  avatar_url: string
  birth_date: date (年龄验证)
  is_minor: bool
  created_at: timestamp

PersonalityVector:
  id: UUID
  user_id: UUID (FK)
  vector: float[128] (Milvus存储)
  confidence: float[128] (每维度置信度)
  version: int
  updated_at: timestamp

Memory:
  id: UUID
  user_id: UUID (FK)
  layer: enum(working|short_term|long_term|episodic|semantic)
  content: text
  embedding: float[768] (检索用)
  importance: float
  created_at: timestamp
  expires_at: timestamp

MatchSession:
  id: UUID
  user_id: UUID (FK)
  candidate_pool: UUID[]
  status: enum(requesting|ready|completed)
  created_at: timestamp

Handshake:
  id: UUID
  match_session_id: UUID (FK)
  user_a_id: UUID
  user_b_id: UUID
  common_topics: json
  portrait_a: text (对方画像)
  portrait_b: text
  status: enum(pending|completed|failed)

Conversation:
  id: UUID
  participants: UUID[]
  type: enum(direct|avatar_icebreak|ai_companion)
  avatar_round_count: int (AI替身已用轮次)
  status: enum(active|takeover_needed|closed)

Message:
  id: UUID
  conversation_id: UUID (FK)
  sender_type: enum(human|ai_avatar|ai_companion)
  sender_id: UUID
  content: text
  content_type: enum(text|image|voice|system)
  ai_flavor_score: float (AI味检测评分，仅ai_avatar类型)
  created_at: timestamp
  recalled: bool
```

### 4.2 新增实体（V1.0 MVP扩展）

```yaml
UserProfile:
  id: UUID
  user_id: UUID (FK)
  soul_portrait: text (AI生成的灵魂画像摘要)
  interest_tags: string[]
  personality_tags: string[]
  bio: string (个性签名)
  portrait_visibility: enum(public|friends_only|private)
  share_card_url: string (分享卡片图片URL)
  updated_at: timestamp

InteractionNode:
  id: UUID
  user_a_id: UUID
  user_b_id: UUID
  type: enum(first_chat|relationship_upgrade|common_topic|highlight)
  summary: text (AI生成的互动摘要)
  round_count: int (累计对话轮次)
  occurred_at: timestamp
  visible: bool (用户可删除/隐藏)

Milestone:
  id: UUID
  relation_id: UUID (关系对ID)
  type: enum(rounds_50|rounds_100|rounds_500|days_7|days_30|days_100)
  review_text: text (AI生成的高光回顾)
  review_card_url: string (回顾卡片图片URL)
  triggered_at: timestamp
  shared: bool

RelationshipGradient:
  id: UUID
  user_a_id: UUID
  user_b_id: UUID
  level: enum(stranger|matched|friend|close_friend)
  score: float (0-100)
  dimensions:
    interaction_freq: float (30%)
    conversation_depth: float (30%)
    personality_fit: float (25%)
    interaction_duration: float (15%)
  manual_override: bool
  updated_at: timestamp

InteractionReminder:
  id: UUID
  relation_id: UUID (FK)
  type: enum(close_friend_3d|friend_7d|matched_14d)
  content: text (AI生成的个性化提醒)
  sent_at: timestamp
  clicked: bool

Notification:
  id: UUID
  user_id: UUID (FK)
  type: enum(message|match|interaction|system)
  title: string
  body: string
  is_read: bool
  related_id: string (关联实体ID)
  created_at: timestamp
  expires_at: timestamp (30天后)

NotificationPreference:
  id: UUID
  user_id: UUID (FK)
  message_notify: bool
  match_notify: bool
  interaction_notify: bool
  system_notify: bool
  do_not_disturb_start: time (默认22:00)
  do_not_disturb_end: time (默认08:00)

Invitation:
  id: UUID
  inviter_id: UUID (FK)
  code: string (唯一追踪码)
  status: enum(pending|accepted|expired)
  invitee_id: UUID (nullable)
  converted_at: timestamp (nullable)
  created_at: timestamp

ShareCard:
  id: UUID
  user_id: UUID (FK)
  type: enum(soul_portrait|highlight_review|handshake)
  image_url: string
  tracking_code: string
  click_count: int
  conversion_count: int
  created_at: timestamp
```

### 4.3 审计日志

```yaml
AuditLog:
  id: UUID
  operation_type: string
  agent_id: string
  user_id: UUID
  input_sanitized: text
  output: text
  permission_level: int
  session_id: string
  trace_id: string
  timestamp: timestamp
```

---

## 五、Agent架构

### 5.1 Agent拓扑

```
┌─────────────────────────────────────────────┐
│                Agent沙箱（独立运行）          │
│                                             │
│  ┌─────────────┐  ┌─────────────────────┐  │
│  │ 人格Agent    │  │ 匹配Agent            │  │
│  │ (Persona)   │  │ (Matcher)           │  │
│  │             │  │                     │  │
│  │ 引导对话    │  │ 语义检索            │  │
│  │ 人格生成    │  │ 契合度计算          │  │
│  │ 记忆管理    │  │ 可解释性生成        │  │
│  └─────────────┘  └─────────────────────┘  │
│                                             │
│  ┌─────────────┐  ┌─────────────────────┐  │
│  │ 替身Agent    │  │ 握手Agent            │  │
│  │ (Avatar)    │  │ (Handshaker)        │  │
│  │             │  │                     │  │
│  │ 风格模仿    │  │ 契合度分析          │  │
│  │ AI味检测    │  │ 话题生成            │  │
│  │ 熔断检测    │  │ 画像卡片生成        │  │
│  │ 越界防火墙  │  │                     │  │
│  └─────────────┘  └─────────────────────┘  │
│                                             │
│  ┌─────────────┐  ┌─────────────────────┐  │
│  │ 记忆Agent    │  │ 关系Agent            │  │
│  │ (Memory)    │  │ (Relationship)      │  │
│  │             │  │                     │  │
│  │ 互动节点识别│  │ 关系梯度计算        │  │
│  │ 高光回顾生成│  │ 互动提醒调度        │  │
│  │ 里程碑触发  │  │ 关系建议生成        │  │
│  └─────────────┘  └─────────────────────┘  │
│                                             │
│  ┌─────────────┐  ┌─────────────────────┐  │
│  │ 画像Agent    │  │ 共创Agent            │  │
│  │ (Portrait)  │  │ (CoCreate)          │  │
│  │             │  │                     │  │
│  │ 灵魂画像生成│  │ 段子/表情包生成     │  │
│  │ 人设卡渲染  │  │ 内容质量评分        │  │
│  │ 分享卡片生成│  │ AI标识标注          │  │
│  └─────────────┘  └─────────────────────┘  │
│                                             │
│  ┌─────────────────────────────────────┐   │
│  │         Skill安全网关                │   │
│  │  输入Schema校验 + 注入检测           │   │
│  │  + 权限校验 + 依赖完整性             │   │
│  └─────────────────────────────────────┘   │
└─────────────────────────────────────────────┘
         │
         │ mTLS + TLS 1.3 (A2A通信)
         │
┌─────────────────────────────────────────────┐
│              确定性校验层（P10硬解耦）        │
│  ┌──────────────┐ ┌──────────────┐          │
│  │ 承诺边界防火墙│ │ 内容安全审核  │          │
│  └──────────────┘ └──────────────┘          │
└─────────────────────────────────────────────┘
```

### 5.2 Agent约束

| 约束 | 值 |
|------|-----|
| 最大步数 | 20步 |
| 连续失败 | 3次升级人工 |
| 调用深度 | 最大10层 |
| 沙箱 | 独立运行，系统调用白名单 |
| A2A通信 | mTLS认证 + TLS 1.3加密 |
| 权限 | Agent权限集 = 用户权限集 ∩ 任务最小权限集 |

---

## 六、安全架构

### 6.1 六层防御

```
Layer 1: 输入沙箱 → 所有外部输入经不可信数据沙箱化
Layer 2: 注入检测 → 间接注入+越狱检测+指令注入检测
Layer 3: 模型路由 → 安全模型路由+内容安全前置
Layer 4: 输出校验 → 确定性规则引擎校验（承诺/价格/法律声明）
Layer 5: 内容安全 → 敏感词+违规内容+自残/自杀关键词熔断
Layer 6: 审计日志 → 全量操作日志+可追溯+可回退
```

### 6.2 关键安全控制

- AI替身输入/输出经 Skill安全网关 四项校验
- 承诺边界防火墙在AI替身每轮输出前执行确定性校验
- 自残/自杀关键词熔断<1s
- 未成年人模式强制开启
- 所有CRUD操作经确定性校验层（硬规则#39）

---

## 七、MVP范围

### 包含
- AI人格系统（引导对话+人格向量+动态演化+五层记忆）
- 智能匹配（语义向量+反馈闭环+可解释性）
- AI替身破冰（去AI味+轮次限制+熔断+越界防火墙）
- AI握手+共同推荐（握手+画像卡片+话题推荐）
- 用户系统（注册登录+年龄验证+隐私设置）
- 基础聊天（文字+表情+图片）
- 安全合规（内容审核+自残熔断+审计日志）
- AI可观测性（OTel GenAI+Token监控）

### 不包含（V1.1+）
- 动态系统（REQ-07xx）
- 语音通话
- 群聊
- 支付/订阅
- 精细化运营后台

---

*下一产出：specs/30-tasks.md*