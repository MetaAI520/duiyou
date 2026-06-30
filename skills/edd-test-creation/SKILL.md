# EDD测试用例补全 Skill
# 触发条件：tasks.md 中有未完成的测试用例，或 evals/dataset.jsonl 覆盖率不足
# 使用方法：Agent按需加载本文件，根据上下文执行测试用例补全流程

## 目的
确保每个需求对应的测试用例在 evals/dataset.jsonl 中完整覆盖，遵循EDD（Evaluation-Driven Development）原则。

## 输入
- specs/10-requirements.md：需求规格
- evals/dataset.jsonl：已有评测数据集
- evals/unit-criteria.md：单元测试标准
- evals/llm-criteria.md：LLM评测标准

## 执行流程
1. 读取 specs/10-requirements.md，提取所有需求ID和验收标准
2. 读取 evals/dataset.jsonl，统计已有测试用例覆盖的需求ID
3. 识别缺失测试用例的需求ID
4. 为每个缺失需求生成测试用例：
   - 正例：验证正确行为
   - 负例：验证错误处理
   - 边界：验证边界条件
   - 对抗：验证对抗性输入
5. 将新用例追加到 evals/dataset.jsonl
6. 更新 evals/unit-criteria.md 和 evals/llm-criteria.md 中的覆盖率统计

## 输出
- 更新的 evals/dataset.jsonl
- 覆盖率报告（新增/已有/总计）

## 硬约束
- 每个需求至少1个正例+1个负例
- AI原生产品：每个需求额外1个对抗性用例
- 遵循AISPC² v1.0公理A7（Small Batches）和硬规则#7（先补测试用例再实现）