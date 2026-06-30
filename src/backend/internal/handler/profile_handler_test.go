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

// newProfileTestRouter 构建个人主页测试路由。
// 认证通过 X-Test-User-ID 头注入（跳过JWT，聚焦handler逻辑，参考 user_handler_test.go 模式）。
// 注意：profile 路由的 :uid 参数与 PUT /profile 冲突，故使用独立路径前缀 /api/v1/profile-test/。
func newProfileTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.ProfileService, *repository.MemoryUserRepo, *repository.MemoryProfileRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	userRepo := repository.NewMemoryUserRepo()
	profileRepo := repository.NewMemoryProfileRepo()
	svc := service.NewProfileService(profileRepo, userRepo)
	flags := &featureflags.Flags{}
	flags.Set("profile_system", flagsOn)
	h := NewProfileHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	// 路由顺序：先匹配具名静态段（portrait/visibility, portrait/share），再匹配 :uid
	r.GET("/api/v1/profile-test/:uid", h.GetProfile)
	r.PUT("/api/v1/profile-test/portrait/visibility", h.UpdateVisibility)
	r.POST("/api/v1/profile-test/portrait/share", h.CreateShareCard)
	return r, svc, userRepo, profileRepo
}

// doProfileJSON 发起JSON请求。userID非空时注入 X-Test-User-ID 头模拟认证。
// idempotencyKey 非空时注入 Idempotency-Key 头（写操作幂等，硬规则#45）。
func doProfileJSON(t *testing.T, r *gin.Engine, method, path, userID, idempotencyKey string, body interface{}) *httptest.ResponseRecorder {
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
	if idempotencyKey != "" {
		req.Header.Set("Idempotency-Key", idempotencyKey)
	}
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// registerTestUser 在 userRepo 创建一个测试用户，返回其 ID。
func registerTestUser(t *testing.T, userRepo *repository.MemoryUserRepo, nickname string) *model.User {
	t.Helper()
	user := model.NewUser("hash-"+nickname, nickname, time.Now().AddDate(-25, 0, 0))
	if err := userRepo.Create(user); err != nil {
		t.Fatalf("create test user %s failed: %v", nickname, err)
	}
	return user
}

// seedProfileForHandler 在 profileRepo 中创建已知画像用于 handler 测试
func seedProfileForHandler(t *testing.T, profileRepo *repository.MemoryProfileRepo, userID, visibility string) {
	t.Helper()
	p := model.NewUserProfile(userID)
	p.SoulPortrait = "AI灵魂画像"
	p.InterestTags = []string{"电影", "吉他"}
	p.PersonalityTags = []string{"理性"}
	p.Bio = "周末看电影"
	p.PortraitVisibility = visibility
	if err := profileRepo.CreateProfile(p); err != nil {
		t.Fatalf("seed profile failed: %v", err)
	}
}

// ===== Feature Flag =====

func TestProfileHandler_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, false)
	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/u_any", "u_viewer", "", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	m := decodeErr(t, w)
	if m["code"] != "FEATURE_DISABLED" {
		t.Errorf("code=%s, want FEATURE_DISABLED", m["code"])
	}
}

func TestProfileHandler_UpdateVisibility_FlagOff(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, false)
	w := doProfileJSON(t, r, http.MethodPut, "/api/v1/profile-test/portrait/visibility", "u_x", "k1",
		gin.H{"visibility": "public"})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

func TestProfileHandler_CreateShareCard_FlagOff(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, false)
	w := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", "u_x", "k2", gin.H{})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== GetProfile =====

func TestGetProfile_Handler_Self(t *testing.T) {
	r, _, userRepo, profileRepo := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	seedProfileForHandler(t, profileRepo, alice.ID, model.PortraitVisibilityPrivate)

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/"+alice.ID, alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["nickname"] != "爱丽丝" {
		t.Errorf("nickname=%v", resp.Profile["nickname"])
	}
	if resp.Profile["is_self"] != true {
		t.Errorf("is_self=%v, want true", resp.Profile["is_self"])
	}
	// 自己看自己（即使 private）：完整画像
	if resp.Profile["soul_portrait"] != "AI灵魂画像" {
		t.Errorf("self should see soul_portrait, got %v", resp.Profile["soul_portrait"])
	}
}

func TestGetProfile_Handler_MeAlias(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/me", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["user_id"] != alice.ID {
		t.Errorf("me alias should resolve to viewerID, got %v", resp.Profile["user_id"])
	}
	if resp.Profile["is_self"] != true {
		t.Errorf("is_self=%v, want true", resp.Profile["is_self"])
	}
}

func TestGetProfile_Handler_Other_Public(t *testing.T) {
	r, _, userRepo, profileRepo := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	seedProfileForHandler(t, profileRepo, alice.ID, model.PortraitVisibilityPublic)
	bob := registerTestUser(t, userRepo, "鲍勃")

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/"+alice.ID, bob.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["is_self"] == true {
		t.Error("is_self should be false for other viewer")
	}
	if resp.Profile["soul_portrait"] != "AI灵魂画像" {
		t.Errorf("public: viewer should see soul_portrait, got %v", resp.Profile["soul_portrait"])
	}
}

func TestGetProfile_Handler_Other_FriendsOnly(t *testing.T) {
	r, _, userRepo, profileRepo := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	seedProfileForHandler(t, profileRepo, alice.ID, model.PortraitVisibilityFriendsOnly)
	bob := registerTestUser(t, userRepo, "鲍勃")

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/"+alice.ID, bob.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["soul_portrait"] != "" {
		t.Errorf("friends_only: soul_portrait should be empty, got %v", resp.Profile["soul_portrait"])
	}
	// 检查 personality_tags 为空数组（隐藏）
	pt, _ := resp.Profile["personality_tags"].([]interface{})
	if len(pt) != 0 {
		t.Errorf("friends_only: personality_tags should be empty, got %v", pt)
	}
}

func TestGetProfile_Handler_Other_Private(t *testing.T) {
	r, _, userRepo, profileRepo := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	seedProfileForHandler(t, profileRepo, alice.ID, model.PortraitVisibilityPrivate)
	bob := registerTestUser(t, userRepo, "鲍勃")

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/"+alice.ID, bob.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["soul_portrait"] != "" || resp.Profile["bio"] != "" {
		t.Errorf("private: all portrait fields should be hidden. sp=%v bio=%v",
			resp.Profile["soul_portrait"], resp.Profile["bio"])
	}
	if resp.Profile["nickname"] != "爱丽丝" {
		t.Errorf("private: nickname should still be visible, got %v", resp.Profile["nickname"])
	}
}

func TestGetProfile_Handler_NotFound(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	_ = registerTestUser(t, userRepo, "viewer")

	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/u_nonexistent", "u_viewer", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d, body=%s", w.Code, w.Body.String())
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

func TestGetProfile_Handler_NoAuth(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, true)
	// 不注入 X-Test-User-ID 头 → viewerID 为空，仍可获取他人 public 主页（viewerID != targetUID）
	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/u_any", "", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 (user not found), got %d", w.Code)
	}
}

// ===== UpdateVisibility =====

func TestUpdateVisibility_Handler_Success(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	w := doProfileJSON(t, r, http.MethodPut, "/api/v1/profile-test/portrait/visibility", alice.ID, "k-vis-1",
		gin.H{"visibility": "public"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Profile map[string]interface{} `json:"profile"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Profile["portrait_visibility"] != "public" {
		t.Errorf("visibility=%v, want public", resp.Profile["portrait_visibility"])
	}
}

func TestUpdateVisibility_Handler_InvalidValue(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	w := doProfileJSON(t, r, http.MethodPut, "/api/v1/profile-test/portrait/visibility", alice.ID, "k-vis-2",
		gin.H{"visibility": "invalid_value"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

func TestUpdateVisibility_Handler_MissingField(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	w := doProfileJSON(t, r, http.MethodPut, "/api/v1/profile-test/portrait/visibility", alice.ID, "k-vis-3", gin.H{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===== CreateShareCard =====

func TestCreateShareCard_Handler_Success(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	w := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", alice.ID, "k-share-1", gin.H{})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		ShareCard map[string]interface{} `json:"share_card"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.ShareCard["tracking_code"] == "" {
		t.Error("tracking_code should not be empty")
	}
	if resp.ShareCard["image_url"] == "" {
		t.Error("image_url should not be empty (placeholder)")
	}
	if resp.ShareCard["type"] != "soul_portrait" {
		t.Errorf("type=%v, want soul_portrait", resp.ShareCard["type"])
	}
}

func TestCreateShareCard_Handler_Idempotent(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	// 第一次创建
	w1 := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", alice.ID, "k-idem-handler", gin.H{})
	if w1.Code != http.StatusCreated {
		t.Fatalf("first create expected 201, got %d, body=%s", w1.Code, w1.Body.String())
	}
	var resp1 struct {
		ShareCard map[string]interface{} `json:"share_card"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)

	// 第二次相同幂等键：service 层幂等返回原 ShareCard（不通过中间件拦截）
	// 注：本测试未挂载全局 idempotency 中间件，直接验证 service 层幂等行为
	w2 := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", alice.ID, "k-idem-handler", gin.H{})
	if w2.Code != http.StatusCreated {
		t.Fatalf("idempotent create expected 201, got %d, body=%s", w2.Code, w2.Body.String())
	}
	var resp2 struct {
		ShareCard map[string]interface{} `json:"share_card"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)

	if resp1.ShareCard["id"] != resp2.ShareCard["id"] {
		t.Errorf("idempotent: same key should return same card. id1=%v id2=%v",
			resp1.ShareCard["id"], resp2.ShareCard["id"])
	}
	if resp1.ShareCard["tracking_code"] != resp2.ShareCard["tracking_code"] {
		t.Errorf("idempotent: tracking_code mismatch. tc1=%v tc2=%v",
			resp1.ShareCard["tracking_code"], resp2.ShareCard["tracking_code"])
	}
}

func TestCreateShareCard_Handler_NoIdempotencyKey(t *testing.T) {
	r, _, userRepo, _ := newProfileTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")

	// 不传 Idempotency-Key 头：service 层兜底返回 INVALID_IDEMPOTENCY_KEY
	w := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", alice.ID, "", gin.H{})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
	if decodeErr(t, w)["code"] != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

func TestCreateShareCard_Handler_UserNotFound(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, true)
	w := doProfileJSON(t, r, http.MethodPost, "/api/v1/profile-test/portrait/share", "u_nonexistent", "k-share-2", gin.H{})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d, body=%s", w.Code, w.Body.String())
	}
}

// ===== 请求追踪 =====

func TestProfileHandler_ErrorContainsRequestID(t *testing.T) {
	r, _, _, _ := newProfileTestRouter(t, true)
	w := doProfileJSON(t, r, http.MethodGet, "/api/v1/profile-test/u_nonexistent", "u_self", "", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
