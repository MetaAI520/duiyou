# 单元测试质量标准 — 队友（duiyou）AI社交APP
# 阶段④ PLAN | 产出日期：2026-06-29
# 方法论：AISPC² v1.0 | 测试金字塔：80%单元/15%集成/5%E2E

## 一、测试金字塔

```
         /\
        /E2E\        5%  - 端到端用户旅程
       /------\
      / 集成测试 \    15% - 服务间交互
     /----------\
    /  单元测试    \  80% - 函数/类/模块
   /--------------\
```

## 二、Go后端单元测试标准

### 2.1 覆盖率要求
| 指标 | 阈值 |
|------|------|
| 行覆盖率 | ≥ 80% |
| 分支覆盖率 | ≥ 70% |
| 函数覆盖率 | ≥ 90% |

### 2.2 测试模式
```go
// 必须覆盖的测试模式

// 1. 正常路径测试
func TestUserService_CreateUser_Success(t *testing.T) { ... }

// 2. 边界条件测试
func TestMatchService_Match_EmptyPool(t *testing.T) { ... }

// 3. 异常路径测试
func TestChatService_SendMessage_DBError(t *testing.T) { ... }

// 4. 并发安全测试
func TestRelationshipService_UpdateGradient_Concurrent(t *testing.T) { ... }

// 5. 幂等性测试
func TestNotificationService_SendNotification_Idempotent(t *testing.T) { ... }
```

### 2.3 各服务测试重点
| 服务 | 重点测试项 |
|------|-----------|
| user-service | 注册/登录流程、JWT签发/验证/刷新、年龄验证逻辑、未成年人模式切换 |
| chat-service | 消息发送/撤回/已读、WebSocket连接管理、会话状态管理 |
| match-service | 匹配请求/候选池/喜欢跳过、反馈闭环 |
| relationship-service | 关系梯度计算（确定性规则引擎）、互动提醒调度 |
| feed-service | 动态发布/查询、时间序/AI策展序切换 |
| profile-service | 个人主页聚合、隐私控制 |
| notification-service | 推送/应用内通知、偏好管理、免打扰 |
| growth-service | 邀请链接生成/追踪、DeepLink |

## 三、Python AI中台单元测试标准

### 3.1 覆盖率要求
| 指标 | 阈值 |
|------|------|
| 行覆盖率 | ≥ 80% |
| 分支覆盖率 | ≥ 70% |

### 3.2 各Agent测试重点
| Agent | 重点测试项 |
|-------|-----------|
| persona-engine | 引导对话流程（正常/跳过/降级）、人格向量生成（维度/置信度）、动态演化（增量更新/版本管理/回滚） |
| memory-engine | 五层记忆分层逻辑、重要性评分、记忆检索（召回率/延迟）、过期清理 |
| match-ai | 语义向量检索、契合度计算（权重验证）、可解释性报告生成（L1/L2/L3完整性） |
| avatar-agent | 风格模仿（AI味检测）、轮次控制（3轮接管）、熔断检测（关键词）、越界防火墙（承诺/表白/金钱/见面） |
| handshake-agent | 人格向量交换、共同话题生成（兴趣交集）、画像卡片生成（字数/公正性/去AI味） |
| relationship-agent | 关系梯度LLM辅助、互动提醒文案、关系建议 |
| portrait-agent | 灵魂画像生成（自然语言）、人设卡渲染 |
| cocreate-agent | 内容共创（段子/表情包/小故事）、AI标识标注 |
| skill-gateway | 输入Schema校验、注入检测、权限校验、依赖完整性 |
| content-safety | 敏感词过滤、自残关键词熔断、承诺边界防火墙 |

### 3.3 LLM调用Mock策略
```python
# 所有LLM调用必须Mock，禁止在单元测试中调用真实API
@pytest.fixture
def mock_llm_response():
    with patch("src.ai.llm_client.chat_completion") as mock:
        mock.return_value = {"content": "mock response", "tokens": 100}
        yield mock

# 必须覆盖LLM调用失败场景
def test_persona_engine_llm_timeout(mock_llm_response):
    mock_llm_response.side_effect = TimeoutError()
    result = persona_engine.generate_portrait(user_id)
    assert result.status == "degraded"
```

## 四、Flutter客户端单元测试标准

### 4.1 覆盖率要求
| 指标 | 阈值 |
|------|------|
| 行覆盖率 | ≥ 70% |

### 4.2 测试重点
- Widget测试：关键UI组件渲染验证
- BLoC/Provider状态管理测试
- 路由导航测试
- 表单验证逻辑测试
- 端侧AI模型推理测试（MediaPipe）

## 五、集成测试标准

### 5.1 覆盖范围
| 集成点 | 测试内容 |
|--------|----------|
| Go服务 ↔ PostgreSQL | CRUD操作、事务、数据一致性 |
| Go服务 ↔ Redis | 缓存读写、过期、分布式锁 |
| Python Agent ↔ Milvus | 向量存储/检索、相似度搜索 |
| Python Agent ↔ Go服务 | API调用、错误处理、重试 |
| Go服务 ↔ Kafka | 消息发送/消费、顺序保证 |
| Python Agent ↔ Kafka | 事件驱动、异步处理 |
| Go服务 ↔ MinIO | 文件上传/下载、签名URL |

### 5.2 测试要求
- 每个集成测试必须验证正常路径和异常路径
- 数据库/消息队列/缓存不可用时的降级行为
- 幂等性验证（写操作携带Idempotency-Key）

## 六、E2E测试标准

### 6.1 核心用户旅程
| 旅程 | 步骤 |
|------|------|
| 新用户引导 | 注册 → AI引导对话 → 灵魂画像生成 → 查看画像 |
| 匹配流程 | 发起匹配 → 浏览候选 → 喜欢 → 匹配成功 → AI握手 |
| 破冰流程 | 匹配成功 → AI替身3轮 → 真人接管 → 继续聊天 |
| 关系管理 | 查看关系页 → 查看记忆回廊 → 收到互动提醒 |
| 内容发布 | 发布动态 → 浏览动态流 → 点赞/评论 |
| 安全熔断 | 发送敏感词 → 审核拦截 → 发送自残关键词 → 熔断触发 |

## 七、测试执行要求

### 7.1 CI门禁
- 所有单元测试必须通过（无失败）
- 行覆盖率≥80%
- 无新增lint警告
- 安全扫描无HIGH/CRITICAL告警

### 7.2 本地开发
- 提交前必须运行 `harness/verify.sh all`
- 新增功能必须同步新增测试
- EDD原则：先写测试用例（evals/dataset.jsonl），再实现功能

### 7.3 测试命名规范
```
格式：Test{Service}_{Function}_{Scenario}
示例：
- TestUserService_Register_ValidPhoneNumber
- TestAvatarAgent_SendMessage_ExceedsThreeRounds
- TestMatchAI_Explain_LowConfidence
```