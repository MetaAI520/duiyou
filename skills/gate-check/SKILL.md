# 门禁自动化验证 Skill
# 触发条件：每个阶段结束时自动触发，或用户显式调用"gate-check"
# 使用方法：Agent按需加载本文件，执行门禁判据自动化验证

## 目的
将阶段路由（Section 2）和验证门禁（Section 9/L1-L10）的判据自动化。当前流程中Agent自判当前阶段→自检门禁条件→声称"通过"→进入下一阶段，所有环节都在Agent黑盒中。gate-check将此变为：自动收集证据→生成Gate报告→人类审阅→人类签发。

## 输入
- paradigm.yaml：当前阶段/复杂度/范式/原则开关/门禁开关
- AGENTS.md：阶段路由判据（Section 2）和门禁定义（Section 9）
- 项目目录结构：检查文件存在性
- evals/：评测结果
- harness/：CI结果

## 执行流程

### 阶段路由检查（Section 2）
- [ ] 检查 strategy/ 目录是否存在且有内容 → 判断阶段0是否通过
- [ ] 检查 specs/00-vision.md 是否存在且非空 → 判断阶段①是否通过
- [ ] 检查 specs/ 四件套是否完整 → 判断阶段②是否通过
- [ ] 检查 design/ 目录是否存在（有UI产品）→ 判断阶段③是否通过
- [ ] 检查 harness/ + evals/ + OpenAPI规范 → 判断阶段④是否通过
- [ ] 检查 tasks.md 是否有未勾选项 → 判断阶段⑤是否通过
- [ ] 检查 L1-L10 门禁报告 → 判断阶段⑥是否通过
- [ ] 检查发布状态 → 判断阶段⑦是否通过
- [ ] 检查度量/复盘产出 → 判断阶段⑧是否通过
- [ ] 检查商业化产出 → 判断阶段⑨是否通过

### 验证门禁检查（Section 9，按paradigm.yaml中enforced_gates开关）
- [ ] **L1 确定性**：检查 harness/ci.yml 存在；检查 lint/type/unit/integration/e2e/security 测试结果
- [ ] **L2 对抗**：检查 verify subagent 报告存在
- [ ] **L3 视觉**：检查 design/ 目录下截图与 design-system.md 一致性
- [ ] **L4 多租户**：检查多租户隔离测试报告（SaaS产品）
- [ ] **L5 影子模式**：检查影子模式运行≥2周 + 准确率达标报告（受监管行业）
- [ ] **L6 AI原生安全**：检查红队测试报告（OWASP LLM Top 10 + ASI10 + AST10）+ 注入防御报告 + 模型供应链SBOM
- [ ] **L7 公平性**：检查公平性评测报告（2-5维度，取决于产品类型）
- [ ] **L8 伦理安全**：检查伦理安全评估报告（心理伤害/未成年人/引用/承诺/人工接管）
- [ ] **L9 临床验证**：检查前瞻性临床试验报告（医疗AI产品）
- [ ] **L10 实时性**：检查实时性性能测试报告（汽车/游戏/IoT/工业）

### Gate签发判定
- 所有强制门禁通过 → **Gate: PASS**
- 有强制门禁失败 → **Gate: FAIL**，列出失败项和修复建议
- 有强制门禁无法自动检查 → **Gate: NEEDS_HUMAN**，列出需要人工确认的项

## 输出
- Gate报告：`{gate_id, stage, status: pass/fail/needs_human, evidence: [...], human_decision_required: true/false, failed_items: [...], suggested_fixes: [...]}`
- 写入 paradigm.yaml 的 compliance.last_gate_check 字段

## 硬约束
- Agent必须实际读取文件检查证据，不得仅凭记忆自评
- 对"NEEDS_HUMAN"的项目，Agent必须明确标记并说明原因
- 与 methodology-lint Skill 联动：Gate通过的前提之一是 methodology-lint 通过
- 不得在门禁不通过时提议进入下一阶段（公理A8：Human Owns Gates）