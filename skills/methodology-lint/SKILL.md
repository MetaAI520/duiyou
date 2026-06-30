# 方法论合规自动检查 Skill
# 触发条件：每个阶段Gate确认时自动触发，或用户显式调用"methodology-lint"
# 使用方法：Agent按需加载本文件，根据检查清单执行自动化合规检查

## 目的
将AGENTS.md Section 15的手动自检清单自动化，确保Agent实际执行了合规检查而非仅凭记忆自评。解决公理A6（AI Is Confidently Wrong）和公理A14（AI Output Must Be Gated）的核心矛盾。

## 输入
- paradigm.yaml：项目范式/复杂度/阶段/原则开关
- AGENTS.md：方法论契约
- 项目目录结构：检查文件存在性
- 文件内容：检查关键文件完整性

## 执行流程

### 1. 基础合规检查（7项，自动）
- [ ] 检查 paradigm.yaml 存在且 stage 字段有效
- [ ] 检查当前阶段产出目录是否存在（如 stage=0 → strategy/ 目录存在）
- [ ] 检查上一阶段门禁判据文件存在（如 stage=3 → specs/ 目录完整）
- [ ] 检查 AGENTS.md 存在且版本匹配（`grep "AISPC² v1.0" AGENTS.md`）
- [ ] 检查 .trae/rules/ 目录存在且至少包含 ai-native.mdc
- [ ] 检查 docs/methodology/ 目录存在（L5教材目录）
- [ ] 检查 memory/ 目录存在

### 2. 阶段特有合规检查（10项，部分自动）
- [ ] stage=0：检查 strategy/ 目录下5个文件存在（competitive-analysis.md, ddd-bounded-contexts.md, model-capability-report.md, ai-security-threat-model.md, ethics-impact-assessment.md）
- [ ] stage=1：检查 specs/00-vision.md 存在且非空
- [ ] stage=2：检查 specs/ 下四件套（10-requirements.md, 20-design.md, 30-tasks.md, 40-acceptance.md）存在
- [ ] stage=3：检查 design/ 目录下 design-system.md 和 chat-first-interaction.md 存在
- [ ] stage=4：检查 harness/ 下 ci.yml, blueprint.yaml, llm-gateway.yaml 存在；evals/dataset.jsonl 存在
- [ ] stage=5：检查 src/ 目录存在；检查 tasks.md 中是否有未勾选项
- [ ] stage=6：检查 L1-L10 门禁报告（根据项目复杂度确定哪些门禁适用）
- [ ] stage=7：检查 harness/shadow-config.yaml 存在（受监管行业）；检查回滚方案文件
- [ ] stage=8：检查 monitoring/ 或等价目录存在；检查复盘报告
- [ ] stage=9：检查商业化文档存在

### 3. 复杂度分级合规检查（自动）
- [ ] 检查 paradigm.yaml 中 project_complexity 字段值在 [non-ai, light, standard, heavy] 中
- [ ] 检查复杂度与目录结构一致（如 heavy 项目应有完整 strategy/ 目录）
- [ ] 检查 Non-AI 项目是否错误配置了 AI 原则强制开关

### 4. 安全/伦理/公平性合规检查（部分自动）
- [ ] 检查 .trae/rules/ai-security.mdc 存在（AI原生产品）
- [ ] 检查 .trae/rules/agentic-security.mdc 存在（含Agent的产品）
- [ ] 检查 .trae/rules/ethics-safety.mdc 存在（高风险产品）
- [ ] 检查 strategy/ai-security-threat-model.md 存在且包含ASI10+AST10
- [ ] 检查 strategy/ethics-impact-assessment.md 存在（AI陪伴/决策产品）
- [ ] 检查 strategy/data-provenance.yaml 存在（AI生成内容产品）
- [ ] 检查 skills/red-team-test/ 存在（AI原生产品）
- [ ] 检查 skills/fairness-eval/ 存在（AI决策产品）
- [ ] 检查 skills/reference-verification/ 存在（AI客服/法律/金融/医疗产品）
- [ ] 检查 skills/prompt-injection-defense/ 存在（AI原生产品）
- [ ] 检查 算法备案材料目录存在（中国《生成式AI办法》适用产品）

## 输出
- 通过项数：__/总项数__
- 自动检查项：通过___项 / 失败___项 / 需人工确认___项
- 不通过项逐项列出及修复建议
- 综合评分：Green（≥90%）/ Yellow（70-89%）/ Red（<70%）

## 硬约束
- Agent必须实际读取文件检查，不得仅凭记忆自评（公理A6）
- 对"需人工确认"的项目，Agent必须明确标记为"需人工确认"而非"通过"
- 输出格式必须与AGENTS.md Section 15的自检结果模板一致
- 检查结果写入 paradigm.yaml 的 compliance.last_lint_pass 和 last_lint_score 字段