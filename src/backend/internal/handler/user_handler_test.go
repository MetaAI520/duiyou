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
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

const testSecret = "test-secret"

// newTestRouter 构建测试路由。认证通过 X-Test-User-ID 头注入（跳过JWT，聚焦handler逻辑）。
// JWT 中间件已由 jwt_auth_test.go 覆盖，此处不重复测试。
func newTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.UserService) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.NewMemoryUserRepo()
	svc := service.NewUserService(repo, testSecret, time.Hour)
	flags := &featureflags.Flags{}
	flags.Set("user_system", flagsOn)
	h := New(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	r.POST("/api/v1/auth/register", h.Register)
	r.POST("/api/v1/auth/login", h.Login)
	r.POST("/api/v1/auth/refresh", h.Refresh)
	r.GET("/api/v1/profile", h.GetProfile)
	r.PUT("/api/v1/profile", h.UpdateProfile)
	return r, svc
}

// doJSON 发起JSON请求。userID非空时注入 X-Test-User-ID 头模拟认证。
func doJSON(t *testing.T, r *gin.Engine, method, path, userID string, body interface{}) *httptest.ResponseRecorder {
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
	req.Header.Set("Idempotency-Key", "key-"+path+"-"+method) // 写操作幂等键
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeErr(t *testing.T, w *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	var m map[string]string
	_ = json.Unmarshal(w.Body.Bytes(), &m)
	return m
}

// ===== Feature Flag =====

func TestRegister_FeatureFlagOff_Returns501(t *testing.T) {
	r, _ := newTestRouter(t, false)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", "",
		gin.H{"phone": "13800000001", "nickname": "小明", "birth_date": "2000-01-01", "sms_code": "123456"})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	m := decodeErr(t, w)
	if m["code"] != "FEATURE_DISABLED" {
		t.Errorf("code=%s, want FEATURE_DISABLED", m["code"])
	}
}

func TestGetProfile_FeatureFlagOff_Returns501(t *testing.T) {
	r, _ := newTestRouter(t, false)
	w := doJSON(t, r, http.MethodGet, "/api/v1/profile", "u_any", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== Register =====

func TestRegister_Success(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", "",
		gin.H{"phone": "13800000001", "nickname": "小明", "birth_date": "2000-01-01", "sms_code": "123456"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User  map[string]interface{} `json:"user"`
		Token string                 `json:"token"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp.Token == "" {
		t.Error("token should not be empty")
	}
	if resp.User["nickname"] != "小明" {
		t.Errorf("nickname=%v, want 小明", resp.User["nickname"])
	}
	// 硬规则：Phone 字段 json:"-" 不返回客户端
	if _, exists := resp.User["phone"]; exists {
		t.Error("phone should not be in response (json:\"-\")")
	}
}

func TestRegister_WrongSMSCode(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", "",
		gin.H{"phone": "13800000002", "nickname": "小明", "birth_date": "2000-01-01", "sms_code": "000000"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

func TestRegister_DuplicatePhone(t *testing.T) {
	r, svc := newTestRouter(t, true)
	_, _, _ = svc.Register("13800000003", "原用户", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", "",
		gin.H{"phone": "13800000003", "nickname": "新用户", "birth_date": "1995-01-01", "sms_code": "123456"})
	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "CONFLICT" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

func TestRegister_InvalidJSON(t *testing.T) {
	r, _ := newTestRouter(t, true)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBufferString(`{invalid`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key-badjson")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestRegister_MissingFields(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/register", "", gin.H{"phone": "13800000004"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===== Login =====

func TestLogin_Success(t *testing.T) {
	r, svc := newTestRouter(t, true)
	_, _, _ = svc.Register("13800000010", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "",
		gin.H{"phone": "13800000010", "sms_code": "123456"})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User  map[string]interface{} `json:"user"`
		Token string                 `json:"token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Token == "" {
		t.Error("token should not be empty")
	}
	if resp.User["nickname"] != "小明" {
		t.Errorf("nickname=%v", resp.User["nickname"])
	}
}

func TestLogin_WrongSMSCode(t *testing.T) {
	r, svc := newTestRouter(t, true)
	_, _, _ = svc.Register("13800000011", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "",
		gin.H{"phone": "13800000011", "sms_code": "000000"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestLogin_UserNotFound(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "",
		gin.H{"phone": "13900000099", "sms_code": "123456"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code mismatch: %s", decodeErr(t, w)["code"])
	}
}

// ===== Refresh =====

func TestRefresh_Success(t *testing.T) {
	r, svc := newTestRouter(t, true)
	user, _, _ := svc.Register("13800000040", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/refresh", user.ID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Token == "" {
		t.Error("token should not be empty")
	}
}

func TestRefresh_UserNotFound(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/refresh", "u_nonexistent", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== GetProfile =====

func TestGetProfile_Success(t *testing.T) {
	r, svc := newTestRouter(t, true)
	user, _, _ := svc.Register("13800000050", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodGet, "/api/v1/profile", user.ID, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User map[string]interface{} `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.User["nickname"] != "小明" {
		t.Errorf("nickname=%v", resp.User["nickname"])
	}
	if _, exists := resp.User["phone"]; exists {
		t.Error("phone should not be in response")
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodGet, "/api/v1/profile", "u_nonexistent", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== UpdateProfile =====

func TestUpdateProfile_PartialUpdate(t *testing.T) {
	r, svc := newTestRouter(t, true)
	user, _, _ := svc.Register("13800000060", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPut, "/api/v1/profile", user.ID,
		gin.H{"nickname": "大明", "avatar_enabled": false})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User map[string]interface{} `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.User["nickname"] != "大明" {
		t.Errorf("nickname=%v, want 大明", resp.User["nickname"])
	}
	if resp.User["avatar_enabled"] != false {
		t.Errorf("avatar_enabled=%v, want false", resp.User["avatar_enabled"])
	}
}

func TestUpdateProfile_PrivacySettings(t *testing.T) {
	r, svc := newTestRouter(t, true)
	user, _, _ := svc.Register("13800000061", "小明", "2000-01-01", "123456")
	// T02.5：更新隐私设置
	w := doJSON(t, r, http.MethodPut, "/api/v1/profile", user.ID,
		gin.H{"portrait_visible": true, "data_collection_ok": true})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User map[string]interface{} `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.User["portrait_visible"] != true {
		t.Errorf("portrait_visible=%v, want true", resp.User["portrait_visible"])
	}
	if resp.User["data_collection_ok"] != true {
		t.Errorf("data_collection_ok=%v, want true", resp.User["data_collection_ok"])
	}
}

func TestUpdateProfile_NotFound(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPut, "/api/v1/profile", "u_nonexistent", gin.H{"nickname": "无名"})
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestUpdateProfile_EmptyBody_NoChange(t *testing.T) {
	r, svc := newTestRouter(t, true)
	user, _, _ := svc.Register("13800000062", "小明", "2000-01-01", "123456")
	w := doJSON(t, r, http.MethodPut, "/api/v1/profile", user.ID, gin.H{})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		User map[string]interface{} `json:"user"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.User["nickname"] != "小明" {
		t.Errorf("nickname changed unexpectedly: %v", resp.User["nickname"])
	}
}

// ===== 请求追踪 =====

func TestError_ContainsRequestID(t *testing.T) {
	r, _ := newTestRouter(t, true)
	w := doJSON(t, r, http.MethodPost, "/api/v1/auth/login", "",
		gin.H{"phone": "13900000099", "sms_code": "123456"})
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
