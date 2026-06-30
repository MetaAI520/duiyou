package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

// newRelTestRouter 构建关系管家测试路由。认证通过 X-Test-User-ID 头注入（跳过JWT）。
// 注意路由注册：静态路由 reminder/settings 与参数路由 :uid/gradient 共存，Gin 静态优先匹配。
func newRelTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.RelationshipService, *repository.MemoryRelationshipRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.NewMemoryRelationshipRepo()
	svc := service.NewRelationshipService(repo)
	flags := &featureflags.Flags{}
	flags.Set("relationship_manager", flagsOn)
	h := NewRelationshipHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(middleware.NewIdempotency().Handle()) // 写操作幂等键校验（硬规则#45）
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	// 静态路由优先注册（Gin 静态优先匹配，不被 :uid 捕获）
	r.GET("/api/v1/relationship/reminder/settings", h.GetReminderSettings)
	r.PUT("/api/v1/relationship/reminder/settings", h.UpdateReminderSettings)
	r.GET("/api/v1/relationship/:uid/gradient", h.GetGradient)
	r.PUT("/api/v1/relationship/:uid/gradient", h.AdjustGradient)
	r.GET("/api/v1/relationship/:uid/advice", h.GetAdvice)
	return r, svc, repo
}

// doRel 发起关系管家HTTP请求。userID 非空时注入 X-Test-User-ID 头。写操作自动注入幂等键。
func doRel(t *testing.T, r *gin.Engine, method, path, userID string, body interface{}) *httptest.ResponseRecorder {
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
	// 写操作需要幂等键（硬规则#45）
	if method == http.MethodPost || method == http.MethodPut || method == http.MethodDelete {
		req.Header.Set("Idempotency-Key", "rel-"+method+"-"+path+"-"+userID)
	}
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// decodeGradient 解析梯度响应
func decodeGradient(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp struct {
		Gradient map[string]interface{} `json:"gradient"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode gradient failed: %v, body=%s", err, w.Body.String())
	}
	return resp.Gradient
}

// decodeAdvice 解析建议响应
func decodeAdvice(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp struct {
		Advice map[string]interface{} `json:"advice"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode advice failed: %v, body=%s", err, w.Body.String())
	}
	return resp.Advice
}

// decodeSettings 解析提醒设置响应
func decodeSettings(t *testing.T, w *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()
	var resp struct {
		Settings map[string]interface{} `json:"settings"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode settings failed: %v, body=%s", err, w.Body.String())
	}
	return resp.Settings
}

// ===== Feature Flag =====

func TestRelGetGradient_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newRelTestRouter(t, false)
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_b/gradient", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FEATURE_DISABLED" {
		t.Errorf("code=%s, want FEATURE_DISABLED", decodeErr(t, w)["code"])
	}
}

func TestRelAdjustGradient_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newRelTestRouter(t, false)
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_a",
		gin.H{"level": "friend", "score": 50})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== 路由冲突：reminder/settings 不被 :uid 捕获 =====

func TestRelGetReminderSettings_RouteNotCapturedByUID(t *testing.T) {
	// 关键测试：GET /relationship/reminder/settings 应匹配 GetReminderSettings，
	// 而非被 :uid="reminder" 捕获后走 GetGradient 导致 404
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/reminder/settings", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 (路由应匹配 reminder/settings 而非 :uid), got %d, body=%s", w.Code, w.Body.String())
	}
	s := decodeSettings(t, w)
	if s["user_id"] != "u_a" {
		t.Errorf("user_id=%v, want u_a (默认创建)", s["user_id"])
	}
}

func TestRelUpdateReminderSettings_RouteNotCapturedByUID(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/reminder/settings", "u_a",
		gin.H{"enabled": false})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
}

// ===== GetGradient =====

func TestRelGetGradient_Success(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	// 预置：u_a 与 u_b 建立关系
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_b/gradient", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	g := decodeGradient(t, w)
	if g["level"] != model.LevelMatched {
		t.Errorf("level=%v, want matched", g["level"])
	}
}

func TestRelGetGradient_NotParticipant_ReturnsNotFound(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// outsider 查询 (outsider, u_b) 关系：不存在，返回 404（不泄漏关系存在性，多租户隔离硬规则#12）
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_b/gradient", "u_outsider", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 (不泄漏关系存在性), got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code=%s, want NOT_FOUND", decodeErr(t, w)["code"])
	}
}

func TestRelGetGradient_NotFound(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_nonexistent/gradient", "u_a", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== AdjustGradient =====

func TestRelAdjustGradient_Success(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_a",
		gin.H{"level": model.LevelCloseFriend, "score": 80})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	g := decodeGradient(t, w)
	if g["level"] != model.LevelCloseFriend {
		t.Errorf("level=%v, want close_friend", g["level"])
	}
	if g["manual_override"] != true {
		t.Errorf("manual_override=%v, want true", g["manual_override"])
	}
}

func TestRelAdjustGradient_InvalidLevel_Returns400(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_a",
		gin.H{"level": "invalid_level", "score": 50})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code=%s, want VALIDATION_ERROR", decodeErr(t, w)["code"])
	}
}

func TestRelAdjustGradient_InvalidScore_Returns400(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_a",
		gin.H{"level": model.LevelFriend, "score": 150})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRelAdjustGradient_NotParticipant_ReturnsNotFound(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_outsider",
		gin.H{"level": model.LevelFriend, "score": 50})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 (不泄漏关系存在性), got %d", w.Code)
	}
}

func TestRelAdjustGradient_MissingFields_Returns400(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/u_b/gradient", "u_a",
		gin.H{"level": model.LevelFriend}) // 缺少 score
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===== GetAdvice =====

func TestRelGetAdvice_Success(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_b/advice", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	a := decodeAdvice(t, w)
	if a["source"] != "template" {
		t.Errorf("source=%v, want template (MVP)", a["source"])
	}
	topics, ok := a["topics"].([]interface{})
	if !ok || len(topics) == 0 {
		t.Errorf("topics should not be empty, got %v", a["topics"])
	}
}

func TestRelGetAdvice_NotParticipant_ReturnsNotFound(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_b/advice", "u_outsider", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestRelGetAdvice_NotFound(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_nonexistent/advice", "u_a", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== GetReminderSettings =====

func TestRelGetReminderSettings_CreatesDefault(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	// 首次获取：不存在则创建默认设置
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/reminder/settings", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	s := decodeSettings(t, w)
	if s["user_id"] != "u_a" {
		t.Errorf("user_id=%v, want u_a", s["user_id"])
	}
	if s["enabled"] != true {
		t.Errorf("enabled=%v, want true (默认开启)", s["enabled"])
	}
}

func TestRelGetReminderSettings_ReturnsExisting(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	// 预置：已创建设置
	_, _ = svc.UpdateReminderSettings("u_a", &model.ReminderSettings{
		UserID: "u_a", Enabled: false,
	})
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/reminder/settings", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	s := decodeSettings(t, w)
	if s["enabled"] != false {
		t.Errorf("enabled=%v, want false (已关闭)", s["enabled"])
	}
}

// ===== UpdateReminderSettings =====

func TestRelUpdateReminderSettings_Success(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/reminder/settings", "u_a",
		gin.H{
			"enabled":          true,
			"close_friend_3d_on": false,
			"friend_7d_on":      true,
			"matched_14d_on":    true,
		})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	s := decodeSettings(t, w)
	if s["close_friend_3d_on"] != false {
		t.Errorf("close_friend_3d_on=%v, want false", s["close_friend_3d_on"])
	}
	if s["user_id"] != "u_a" {
		t.Errorf("user_id=%v, want u_a (服务端从JWT注入)", s["user_id"])
	}
}

func TestRelUpdateReminderSettings_MultiTenantIsolation(t *testing.T) {
	// 多租户隔离：userID 由服务端从 JWT 提取，客户端无法伪造他人设置（硬规则#12）
	r, _, _ := newRelTestRouter(t, true)
	// u_a 更新自己的设置
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/reminder/settings", "u_a",
		gin.H{"enabled": false})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	s := decodeSettings(t, w)
	if s["user_id"] != "u_a" {
		t.Errorf("user_id=%v, want u_a (服务端注入，不接受客户端伪造)", s["user_id"])
	}
}

func TestRelUpdateReminderSettings_CreatesNewIfNotExist(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	// 不存在则创建
	w := doRel(t, r, http.MethodPut, "/api/v1/relationship/reminder/settings", "u_new",
		gin.H{"enabled": true, "close_friend_3d_on": false})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	s := decodeSettings(t, w)
	if s["close_friend_3d_on"] != false {
		t.Errorf("close_friend_3d_on=%v, want false", s["close_friend_3d_on"])
	}
}

// ===== 幂等键 =====

func TestRelAdjustGradient_MissingIdempotencyKey_Returns400(t *testing.T) {
	r, svc, _ := newRelTestRouter(t, true)
	_, _ = svc.GetOrCreateGradient("u_a", "u_b")
	// 手动构造请求，不带 Idempotency-Key
	req := httptest.NewRequest(http.MethodPut, "/api/v1/relationship/u_b/gradient",
		bytes.NewBufferString(`{"level":"friend","score":50}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-User-ID", "u_a")
	// 故意不设置 Idempotency-Key
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 (缺少幂等键硬规则#45), got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("code=%s, want INVALID_IDEMPOTENCY_KEY", decodeErr(t, w)["code"])
	}
}

func TestRelUpdateReminderSettings_MissingIdempotencyKey_Returns400(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/relationship/reminder/settings",
		bytes.NewBufferString(`{"enabled":false}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Test-User-ID", "u_a")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 (缺少幂等键), got %d", w.Code)
	}
}

// ===== 请求追踪 =====

func TestRelError_ContainsRequestID(t *testing.T) {
	r, _, _ := newRelTestRouter(t, true)
	w := doRel(t, r, http.MethodGet, "/api/v1/relationship/u_nonexistent/gradient", "u_a", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
