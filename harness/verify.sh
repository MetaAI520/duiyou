#!/bin/bash
# ============================================================
# 自动化验证脚本 — 队友（duiyou）AI社交APP
# 阶段④ PLAN | 产出日期：2026-06-29
# 方法论：AISPC² v1.0 | L1确定性门禁
#
# 用法：bash harness/verify.sh [all|lint|unit|integration|e2e|security|coverage|gate]
# ============================================================

set -euo pipefail

# 颜色输出
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

PASS_COUNT=0
FAIL_COUNT=0
GATE_FILE="harness/gate-status.txt"

log_pass() {
    echo -e "${GREEN}[PASS]${NC} $1"
    PASS_COUNT=$((PASS_COUNT + 1))
}

log_fail() {
    echo -e "${RED}[FAIL]${NC} $1"
    FAIL_COUNT=$((FAIL_COUNT + 1))
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

# ============================================================
# 1. Lint检查
# ============================================================
run_lint() {
    echo "=== 1. Lint & Type Check ==="

    # Go Lint
    if [ -d "src/backend" ]; then
        echo "--- Go Lint ---"
        cd src/backend
        if go vet ./... 2>&1; then
            log_pass "Go vet passed"
        else
            log_fail "Go vet failed"
        fi
        if go run honnef.co/go/tools/cmd/staticcheck@latest ./... 2>&1; then
            log_pass "Go staticcheck passed"
        else
            log_fail "Go staticcheck failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/backend/ not found, skipping Go lint"
    fi

    # Python Lint
    if [ -d "src/ai" ]; then
        echo "--- Python Lint ---"
        cd src/ai
        if ruff check . 2>&1; then
            log_pass "Ruff lint passed"
        else
            log_fail "Ruff lint failed"
        fi
        if mypy . --ignore-missing-imports 2>&1; then
            log_pass "Mypy type check passed"
        else
            log_fail "Mypy type check failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/ai/ not found, skipping Python lint"
    fi

    # Flutter Lint
    if [ -d "src/client" ]; then
        echo "--- Flutter Lint ---"
        cd src/client
        if flutter analyze 2>&1; then
            log_pass "Flutter analyze passed"
        else
            log_fail "Flutter analyze failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/client/ not found, skipping Flutter lint"
    fi
}

# ============================================================
# 2. 单元测试
# ============================================================
run_unit() {
    echo "=== 2. Unit Tests ==="

    # Go Unit Tests
    if [ -d "src/backend" ]; then
        echo "--- Go Unit Tests ---"
        cd src/backend
        if go test ./... -v -race -coverprofile=coverage.out -covermode=atomic -count=1 2>&1; then
            log_pass "Go unit tests passed"
            COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}')
            echo "  Go Coverage: $COVERAGE"
            if [[ "${COVERAGE%\%}" -ge 80 ]]; then
                log_pass "Go coverage >= 80%: $COVERAGE"
            else
                log_fail "Go coverage < 80%: $COVERAGE"
            fi
        else
            log_fail "Go unit tests failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/backend/ not found, skipping Go unit tests"
    fi

    # Python Unit Tests
    if [ -d "src/ai" ]; then
        echo "--- Python Unit Tests ---"
        cd src/ai
        if pytest tests/ -v --cov=. --cov-report=term --cov-fail-under=80 -x 2>&1; then
            log_pass "Python unit tests passed"
        else
            log_fail "Python unit tests failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/ai/ not found, skipping Python unit tests"
    fi

    # Flutter Unit Tests
    if [ -d "src/client" ]; then
        echo "--- Flutter Unit Tests ---"
        cd src/client
        if flutter test --coverage 2>&1; then
            log_pass "Flutter unit tests passed"
        else
            log_fail "Flutter unit tests failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/client/ not found, skipping Flutter unit tests"
    fi
}

# ============================================================
# 3. 集成测试
# ============================================================
run_integration() {
    echo "=== 3. Integration Tests ==="

    if [ -f "docker-compose.test.yml" ]; then
        echo "--- Starting test services ---"
        docker compose -f docker-compose.test.yml up -d --wait 2>&1
        sleep 10

        if [ -d "tests/integration" ]; then
            cd tests/integration
            if pytest . -v --tb=short 2>&1; then
                log_pass "Integration tests passed"
            else
                log_fail "Integration tests failed"
            fi
            cd - > /dev/null
        else
            log_warn "tests/integration/ not found"
        fi

        docker compose -f docker-compose.test.yml down -v 2>&1
    else
        log_warn "docker-compose.test.yml not found, skipping integration tests"
    fi
}

# ============================================================
# 4. E2E测试
# ============================================================
run_e2e() {
    echo "=== 4. E2E Tests ==="

    if [ -d "src/client/integration_test" ]; then
        cd src/client
        # 使用Flutter Driver或Integration Test
        if flutter test integration_test/ -d web-server 2>&1; then
            log_pass "E2E tests passed"
        else
            log_fail "E2E tests failed"
        fi
        cd - > /dev/null
    else
        log_warn "src/client/integration_test/ not found, skipping E2E tests"
    fi
}

# ============================================================
# 5. 安全扫描（含SAST+许可证扫描）
# ============================================================
run_security() {
    echo "=== 5. Security Scan ==="

    # SAST (Semgrep)
    if command -v semgrep &> /dev/null; then
        if semgrep --config p/default --error . 2>&1; then
            log_pass "Semgrep SAST passed"
        else
            log_fail "Semgrep SAST found issues"
        fi
    else
        log_warn "semgrep not installed, skipping SAST"
    fi

    # 依赖扫描 (Go)
    if [ -f "src/backend/go.mod" ]; then
        if go list -json -deps ./src/backend/... 2>&1 | docker run -i ghcr.io/google/osv-scanner:latest --lockfile=/dev/stdin 2>&1; then
            log_pass "Go dependency scan passed"
        else
            log_fail "Go dependency scan found vulnerabilities"
        fi
    fi

    # 依赖扫描 (Python)
    if [ -f "src/ai/requirements.txt" ]; then
        if pip-audit -r src/ai/requirements.txt 2>&1; then
            log_pass "Python dependency scan passed"
        else
            log_fail "Python dependency scan found vulnerabilities"
        fi
    fi

    # Docker镜像扫描
    if command -v trivy &> /dev/null; then
        if trivy fs --severity CRITICAL,HIGH . 2>&1; then
            log_pass "Trivy filesystem scan passed"
        else
            log_fail "Trivy filesystem scan found issues"
        fi
    else
        log_warn "trivy not installed, skipping Docker image scan"
    fi

    # 许可证合规扫描
    if [ -f "src/ai/requirements.txt" ]; then
        if pip-licenses --allow-only="MIT;Apache-2.0;BSD;MPL-2.0;LGPL" 2>&1; then
            log_pass "License compliance passed"
        else
            log_fail "License compliance found issues"
        fi
    fi
}

# ============================================================
# 6. 覆盖率检查
# ============================================================
run_coverage() {
    echo "=== 6. Coverage Check ==="

    # 测试金字塔：80%单元/15%集成/5%E2E
    local MIN_LINE_COVERAGE=80
    local MIN_BRANCH_COVERAGE=70

    if [ -f "src/backend/coverage.out" ]; then
        go tool cover -func=src/backend/coverage.out | tail -1
    fi

    log_warn "Coverage thresholds: line=${MIN_LINE_COVERAGE}%, branch=${MIN_BRANCH_COVERAGE}%"
}

# ============================================================
# 7. 评测数据集回归
# ============================================================
run_eval_regression() {
    echo "=== 7. Eval Dataset Regression ==="

    if [ -f "evals/dataset.jsonl" ]; then
        local total=$(wc -l < evals/dataset.jsonl)
        echo "Total eval cases: $total"
        if [ "$total" -ge 20 ]; then
            log_pass "Eval dataset has >= 20 cases: $total"
        else
            log_fail "Eval dataset has < 20 cases: $total (need >= 20)"
        fi
    else
        log_fail "evals/dataset.jsonl not found"
    fi
}

# ============================================================
# 8. Gate状态汇总
# ============================================================
run_gate() {
    echo ""
    echo "=============================================="
    echo "  L1 Gate Status Summary"
    echo "=============================================="
    echo "  PASS: $PASS_COUNT"
    echo "  FAIL: $FAIL_COUNT"
    echo "=============================================="

    # 写入Gate状态文件
    if [ $FAIL_COUNT -eq 0 ]; then
        echo "L1:PASS $(date -u +%Y-%m-%dT%H:%M:%SZ)" > "$GATE_FILE"
        echo -e "${GREEN}L1 Gate: PASSED${NC}"
        exit 0
    else
        echo "L1:FAIL $(date -u +%Y-%m-%dT%H:%M:%SZ) fail_count=$FAIL_COUNT" > "$GATE_FILE"
        echo -e "${RED}L1 Gate: FAILED ($FAIL_COUNT failures)${NC}"
        exit 1
    fi
}

# ============================================================
# 主入口
# ============================================================
case "${1:-all}" in
    all)
        run_lint
        run_unit
        run_integration
        run_e2e
        run_security
        run_coverage
        run_eval_regression
        run_gate
        ;;
    lint)
        run_lint
        ;;
    unit)
        run_unit
        ;;
    integration)
        run_integration
        ;;
    e2e)
        run_e2e
        ;;
    security)
        run_security
        ;;
    coverage)
        run_coverage
        ;;
    eval)
        run_eval_regression
        ;;
    gate)
        run_gate
        ;;
    *)
        echo "Usage: $0 [all|lint|unit|integration|e2e|security|coverage|eval|gate]"
        exit 1
        ;;
esac