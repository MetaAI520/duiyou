#!/bin/bash
# AISPC² v2.0 Bootstrap Script
# 一键初始化项目结构，与 docs/methodology/AISPC²-v2.0-终极完整版.md 第11章完全对齐
# 用法：bash bootstrap.sh [project_name] [complexity: non-ai|light|standard|heavy]

set -e

PROJECT_NAME="${1:-my-ai-project}"
COMPLEXITY="${2:-standard}"
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"

echo "================================================"
echo " AISPC² v2.0 Bootstrap"
echo " Project: $PROJECT_NAME"
echo " Complexity: $COMPLEXITY"
echo "================================================"

# ============================================================
# L2: Trae/Cursor 原生规则（条件触发）
# ============================================================
mkdir -p .trae/rules
touch .trae/rules/ai-native.mdc
touch .trae/rules/regulated-finance.mdc
touch .trae/rules/ai-security.mdc
touch .trae/rules/ethics-safety.mdc
touch .trae/rules/frontend.mdc
touch .trae/rules/skill-authoring.mdc

mkdir -p .cursor/rules

# ============================================================
# 阶段0: STRATEGY
# ============================================================
mkdir -p strategy
touch strategy/competitive-analysis.md
touch strategy/ddd-domain-boundary.md
touch strategy/wizard-oz-notes.md
touch strategy/model-capability-report.md
touch strategy/baseline-evaluation.md
touch strategy/ai-security-threat-model.md
touch strategy/ethics-impact-assessment.md
touch strategy/data-classification.md
touch strategy/data-provenance.yaml
touch strategy/tech-stack-selection.md

# ============================================================
# 阶段①-②: VISION + SPECIFY
# ============================================================
mkdir -p specs/50-adrs
mkdir -p specs/baseline
touch specs/00-vision.md
touch specs/10-requirements.md
touch specs/20-design.md
touch specs/30-tasks.md
touch specs/40-acceptance.md

# ============================================================
# 阶段③: DESIGN（有UI产品）
# ============================================================
mkdir -p design/high-fidelity
touch design/design-system.md
touch design/chat-first-interaction.md
touch design/prototype-link.md

# ============================================================
# 阶段④: PLAN
# ============================================================
mkdir -p harness
mkdir -p evals/bad-cases
touch evals/dataset.jsonl
touch evals/unit-criteria.md
touch evals/llm-criteria.md
touch evals/model-evaluation.md
touch evals/fairness-eval.md
touch harness/ci.yml
touch harness/blueprint.yaml
touch harness/feedback.yaml
touch harness/llm-gateway.yaml
touch harness/runtime-model-router.yaml
touch harness/shadow-config.yaml
touch harness/otel-genai.yaml
touch harness/verify.sh
chmod +x harness/verify.sh

# ============================================================
# 阶段⑤-⑥: BUILD + VERIFY
# ============================================================
mkdir -p src/agent
mkdir -p src/api
mkdir -p src/web
mkdir -p tests
mkdir -p fixtures
mkdir -p infra
mkdir -p telemetry

# ============================================================
# L4: Skills（能力模块容器，具体SKILL.md按需创建）
# ============================================================
mkdir -p skills/edd-test-creation/references
mkdir -p skills/compliance-check/references
mkdir -p skills/multi-tenant-verify/references
mkdir -p skills/shadow-mode-eval/references
mkdir -p skills/red-team-test/references
mkdir -p skills/prompt-injection-defense/references
mkdir -p skills/fairness-eval/references
mkdir -p skills/reference-verification/references
mkdir -p skills/methodology-lint/references
mkdir -p skills/gate-check/references
mkdir -p skills/methodology-consultant/references

# ============================================================
# L5: 完整教材 + Memory + 商业化
# ============================================================
mkdir -p docs/methodology
mkdir -p memory
touch memory/project_memory.md
touch memory/decisions.md
mkdir -p memory/$(date +%Y%m%d)

mkdir -p commercial

# ============================================================
# 更新 paradigm.yaml
# ============================================================
if [ -f "paradigm.yaml" ]; then
    sed -i "s/project_name: \"\"/project_name: \"$PROJECT_NAME\"/" paradigm.yaml
    sed -i "s/project_complexity: .*/project_complexity: $COMPLEXITY/" paradigm.yaml
    sed -i "s/bootstrap_completed: false/bootstrap_completed: true/" paradigm.yaml
    echo "  paradigm.yaml updated"
else
    echo "  WARNING: paradigm.yaml not found, skipping update"
fi

echo ""
echo "================================================"
echo " Bootstrap complete! 所有目录与文档第11章完全对齐。"
echo ""
echo " Directory structure:"
echo "   .trae/rules/  - L2 Trae原生规则（条件触发）"
echo "   .cursor/rules/ - L2 Cursor原生规则"
echo "   strategy/     - 阶段0: 竞品分析/DDD/模型能力/安全/伦理/数据"
echo "   specs/        - 阶段①-②: Vision/Requirements/Design/Tasks/ADRs/Baseline"
echo "   design/       - 阶段③: 设计系统/Chat-First/高保真/原型"
echo "   harness/      - 阶段④: CI/蓝图/LLM Gateway/路由/OTel/验证"
echo "   evals/        - 阶段④: 评测数据集/标准/模型评估/公平性/BadCases"
echo "   src/          - 阶段⑤: agent/api/web"
echo "   tests/        - 测试代码"
echo "   fixtures/     - 测试夹具"
echo "   infra/        - 基础设施配置"
echo "   telemetry/    - 遥测/可观测性"
echo "   skills/       - L4 能力模块（11个预置Skill）"
echo "   docs/         - L5 完整教材"
echo "   memory/       - 项目记忆（自动维护）"
echo "   commercial/   - 阶段⑨: 商业化产出"
echo ""
echo " Next steps:"
echo "   1. 编辑 paradigm.yaml 确认 paradigm/product_types/industry"
echo "   2. 编辑 strategy/ 完成阶段0产出"
echo "   3. 按需编辑 .trae/rules/*.mdc 规则文件"
echo "   4. 运行 methodology-lint Skill 验证结构完整性"
echo "================================================"