package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

// newMemoryTestRouter 构建记忆回廊测试路由。认证通过 X-Test-User-ID 头注入（跳过JWT）。
func newMemoryTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.MemoryService, *repository.MemoryMemoryRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.NewMemoryMemoryRepo()
	svc := service.NewMemoryService(repo)
	flags := &featureflags.Flags{}
	flags.Set("memory_corridor", flagsOn)
	h := NewMemoryHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	r.GET("/api/v1/memory-corridor/:uid", h.GetTimeline)
	r.GET("/api/v1/memory-corridor/:uid/highlights", h.ListHighlights)
	r.POST("/api/v1/memory-corridor/:uid/highlights/:id/share", h.ShareHighlight)
	r.GET("/api/v1/memory-corridor/search", h.SearchMemory)
	return r, svc, repo
}

// doMem 发起记忆回廊HTTP请求。userID非空时注入 X-Test-User-ID 头。
func doMem(t *testing.T, r *gin.Engine, method, path, userID string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		buf.Write(b)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "mem-"+method+"-"+path+"-"+userID)
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// seedPairInteractions 通过 service 创建互动数据（含里程碑触发）
func seedPairInteractions(t *testing.T, svc *service.MemoryService, userA, userB string, roundCount int, at time.Time) {
	t.Helper()
	_, _, err := svc.RecordInteraction(userA, userB, model.InteractionTypeCommonTopic, roundCount, at)
	if err != nil {
		t.Fatalf("seed interaction: %v", err)
	}
}

// ===== Feature Flag (硬规则#10) =====

func TestMemoryGetTimeline_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, false)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FEATURE_DISABLED" {
		t.Errorf("code=%s, want FEATURE_DISABLED", decodeErr(t, w)["code"])
	}
}

func TestMemoryListHighlights_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, false)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

func TestMemoryShareHighlight_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, false)
	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/ms_1/share", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

func TestMemorySearch_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, false)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/search?q=test", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== GetTimeline (REQ-1101, AC-29) =====

func TestMemoryGetTimeline_Success(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	now := time.Now()
	seedPairInteractions(t, svc, "u_a", "u_b", 5, now)
	seedPairInteractions(t, svc, "u_a", "u_b", 10, now.Add(time.Hour))
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 2 {
		t.Errorf("nodes len=%d, want 2", len(resp.Nodes))
	}
	// 倒序：后发生的在前
	if resp.Nodes[0]["round_count"].(float64) != 10 {
		t.Errorf("first round=%v, want 10 (倒序)", resp.Nodes[0]["round_count"])
	}
}

func TestMemoryGetTimeline_Empty(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 0 {
		t.Errorf("nodes len=%d, want 0", len(resp.Nodes))
	}
}

func TestMemoryGetTimeline_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 5, time.Now())
	// u_outsider 查询 u_a/u_b 的时间线 → 应返回空（AC-29.4）
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_a", "u_outsider", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 0 {
		t.Errorf("outsider got %d nodes, want 0 (AC-29.4 仅双方可见)", len(resp.Nodes))
	}
}

func TestMemoryGetTimeline_SameUser_ValidationError(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_a", "u_a", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code=%s, want VALIDATION_ERROR", decodeErr(t, w)["code"])
	}
}

// ===== ListHighlights (REQ-1102, AC-30) =====

func TestMemoryListHighlights_Success(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	// 50轮 → 触发 rounds_50
	seedPairInteractions(t, svc, "u_a", "u_b", 50, time.Now())
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Milestones) != 1 {
		t.Errorf("milestones len=%d, want 1 (rounds_50)", len(resp.Milestones))
	}
	if resp.Milestones[0]["type"] != "rounds_50" {
		t.Errorf("type=%v, want rounds_50", resp.Milestones[0]["type"])
	}
}

func TestMemoryListHighlights_Empty(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Milestones) != 0 {
		t.Errorf("milestones len=%d, want 0", len(resp.Milestones))
	}
}

func TestMemoryListHighlights_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 50, time.Now())
	// u_outsider 查询 u_a/u_b 的高光 → 应返回空（AC-29.4）
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_a/highlights", "u_outsider", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Milestones) != 0 {
		t.Errorf("outsider got %d milestones, want 0 (AC-29.4)", len(resp.Milestones))
	}
}

// ===== ShareHighlight (REQ-1102, AC-30.3, 幂等硬规则#45) =====

func TestMemoryShareHighlight_Success(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 50, time.Now())
	// 先获取高光ID
	hlResp := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	var hl struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(hlResp.Body.Bytes(), &hl)
	highlightID := hl.Milestones[0]["id"].(string)

	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/"+highlightID+"/share", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Milestone map[string]interface{} `json:"milestone"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Milestone["shared"] != true {
		t.Errorf("shared=%v, want true (AC-30.3)", resp.Milestone["shared"])
	}
}

func TestMemoryShareHighlight_Idempotent(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 50, time.Now())
	hlResp := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	var hl struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(hlResp.Body.Bytes(), &hl)
	highlightID := hl.Milestones[0]["id"].(string)

	// 第一次分享
	doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/"+highlightID+"/share", "u_a", nil)
	// 重复分享应幂等返回200，不报错
	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/"+highlightID+"/share", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 for idempotent share, got %d (硬规则#45)", w.Code)
	}
}

func TestMemoryShareHighlight_NotFound(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/ms_nonexistent/share", "u_a", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code=%s, want NOT_FOUND", decodeErr(t, w)["code"])
	}
}

func TestMemoryShareHighlight_NotInRelation_Forbidden(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 50, time.Now())
	hlResp := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/u_b/highlights", "u_a", nil)
	var hl struct {
		Milestones []map[string]interface{} `json:"milestones"`
	}
	_ = json.Unmarshal(hlResp.Body.Bytes(), &hl)
	highlightID := hl.Milestones[0]["id"].(string)

	// u_a/u_c 试图分享 u_a/u_b 的里程碑（relation_id 不匹配）
	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_c/highlights/"+highlightID+"/share", "u_a", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 (多租户隔离), got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FORBIDDEN" {
		t.Errorf("code=%s, want FORBIDDEN (AC-29.4)", decodeErr(t, w)["code"])
	}
}

// ===== SearchMemory (REQ-1103, AC-31) =====

func TestMemorySearch_Success(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 5, time.Now())
	// 搜索"共同"应匹配 common_topic 节点（Summary="发现共同话题"）
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/search?q=%E5%85%B1%E5%90%8C", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 1 {
		t.Errorf("nodes len=%d, want 1 (匹配共同)", len(resp.Nodes))
	}
}

func TestMemorySearch_NoMatch(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 5, time.Now())
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/search?q=%E4%B8%8D%E5%AD%98%E5%9C%A8", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 0 {
		t.Errorf("nodes len=%d, want 0 (无匹配)", len(resp.Nodes))
	}
}

func TestMemorySearch_EmptyQuery_ValidationError(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/search?q=", "u_a", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code=%s, want VALIDATION_ERROR", decodeErr(t, w)["code"])
	}
}

func TestMemorySearch_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newMemoryTestRouter(t, true)
	seedPairInteractions(t, svc, "u_a", "u_b", 5, time.Now())
	// u_outsider 搜索不应返回 u_a 的节点
	w := doMem(t, r, http.MethodGet, "/api/v1/memory-corridor/search?q=%E5%85%B1%E5%90%8C", "u_outsider", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Nodes []map[string]interface{} `json:"nodes"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Nodes) != 0 {
		t.Errorf("outsider got %d, want 0 (多租户隔离)", len(resp.Nodes))
	}
}

// ===== 请求追踪 (硬规则#53) =====

func TestMemoryError_ContainsRequestID(t *testing.T) {
	r, _, _ := newMemoryTestRouter(t, true)
	w := doMem(t, r, http.MethodPost, "/api/v1/memory-corridor/u_b/highlights/ms_nonexistent/share", "u_a", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
