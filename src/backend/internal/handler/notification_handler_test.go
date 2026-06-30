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

// newNotifTestRouter 构建通知系统测试路由。
// 认证通过 X-Test-User-ID 头注入（跳过JWT，聚焦handler逻辑，参考 profile_handler_test.go 模式）。
// 路由注册顺序：静态段（read-all/settings/register-push-token）先于参数段（:id/read），
// 与 main.go 集成顺序一致（Gin 静态优先匹配）。
func newNotifTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.NotificationService, *repository.MemoryUserRepo, *repository.MemoryNotificationRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	userRepo := repository.NewMemoryUserRepo()
	notifRepo := repository.NewMemoryNotificationRepo()
	svc := service.NewNotificationService(notifRepo, userRepo)
	flags := &featureflags.Flags{}
	flags.Set("notification_system", flagsOn)
	h := NewNotificationHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	// 注册顺序：静态路由先于 :id 参数路由（Gin 静态优先）
	r.GET("/api/v1/notifications", h.ListNotifications)
	r.PUT("/api/v1/notifications/read-all", h.MarkAllRead)
	r.GET("/api/v1/notifications/settings", h.GetSettings)
	r.PUT("/api/v1/notifications/settings", h.UpdateSettings)
	r.POST("/api/v1/notifications/register-push-token", h.RegisterPushToken)
	r.PUT("/api/v1/notifications/:id/read", h.MarkRead)
	return r, svc, userRepo, notifRepo
}

// doNotifJSON 发起JSON请求。userID 非空注入 X-Test-User-ID；idempKey 非空注入 Idempotency-Key。
func doNotifJSON(t *testing.T, r *gin.Engine, method, path, userID, idempKey string, body interface{}) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buf.Write(b)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if idempKey != "" {
		req.Header.Set(middleware.IdempotencyHeader, idempKey)
	}
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// notifBoolPtr 辅助构造 *bool（避免与 handler 包内其他 helper 冲突）。
func notifBoolPtr(b bool) *bool { return &b }

// ===== Feature Flag =====

func TestNotificationHandler_FlagOff_List(t *testing.T) {
	r, _, _, _ := newNotifTestRouter(t, false)
	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications", "u_1", "", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FEATURE_DISABLED" {
		t.Errorf("code mismatch")
	}
}

func TestNotificationHandler_FlagOff_RegisterPushToken(t *testing.T) {
	r, _, _, _ := newNotifTestRouter(t, false)
	w := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", "u_1", "k1",
		gin.H{"token": "t", "platform": "ios"})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== ListNotifications =====

func TestListNotifications_Handler_Success(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "新消息", "小明给你发了一条消息", "msg_1")
	svc.CreateNotification(alice.ID, model.NotificationTypeSystem, "系统", "欢迎使用", "")

	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Notifications []map[string]interface{} `json:"notifications"`
		UnreadCount   int                      `json:"unread_count"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Notifications) != 2 {
		t.Errorf("len=%d, want 2", len(resp.Notifications))
	}
	if resp.UnreadCount != 2 {
		t.Errorf("unread=%d, want 2", resp.UnreadCount)
	}
}

func TestListNotifications_Handler_FilterByType(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "m1", "b1", "")
	svc.CreateNotification(alice.ID, model.NotificationTypeSystem, "s1", "b2", "")

	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications?type=message", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Notifications []map[string]interface{} `json:"notifications"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Notifications) != 1 {
		t.Errorf("filter message len=%d, want 1", len(resp.Notifications))
	}
}

func TestListNotifications_Handler_InvalidType(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications?type=unknown", alice.ID, "", nil)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code mismatch")
	}
}

func TestListNotifications_Handler_MultiTenantIsolation(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	bob := registerTestUser(t, userRepo, "鲍勃")
	svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "alice-only", "b", "")
	svc.CreateNotification(bob.ID, model.NotificationTypeMessage, "bob-only", "b", "")

	// alice 只能看自己的通知
	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Notifications []map[string]interface{} `json:"notifications"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Notifications) != 1 {
		t.Fatalf("multi-tenant leak: len=%d", len(resp.Notifications))
	}
	if resp.Notifications[0]["title"] != "alice-only" {
		t.Errorf("should only see own notifications, got %v", resp.Notifications[0]["title"])
	}
}

// ===== MarkRead =====

func TestMarkRead_Handler_Success(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	n, _ := svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "t", "b", "msg_1")

	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/"+n.ID+"/read", alice.ID, "k1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestMarkRead_Handler_NotFound(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/n_none/read", alice.ID, "k1", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "NOT_FOUND" {
		t.Errorf("code mismatch")
	}
}

func TestMarkRead_Handler_CrossTenant(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	bob := registerTestUser(t, userRepo, "鲍勃")
	n, _ := svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "t", "b", "")
	// bob 试图标记 alice 的通知 -> 404（多租户硬规则#12）
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/"+n.ID+"/read", bob.ID, "k1", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for cross-tenant, got %d", w.Code)
	}
}

// ===== MarkAllRead =====

func TestMarkAllRead_Handler_Success(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	svc.CreateNotification(alice.ID, model.NotificationTypeMessage, "m1", "b1", "")
	svc.CreateNotification(alice.ID, model.NotificationTypeSystem, "s1", "b2", "")

	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/read-all", alice.ID, "k1", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	// 验证未读数清零
	listW := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications", alice.ID, "", nil)
	var resp struct {
		UnreadCount int `json:"unread_count"`
	}
	_ = json.Unmarshal(listW.Body.Bytes(), &resp)
	if resp.UnreadCount != 0 {
		t.Errorf("unread=%d, want 0 after markallread", resp.UnreadCount)
	}
}

// ===== GetSettings =====

func TestGetSettings_Handler_DefaultWhenAbsent(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications/settings", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Preference map[string]interface{} `json:"preference"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Preference["message_notify"] != true {
		t.Errorf("default message_notify should be true, got %v", resp.Preference["message_notify"])
	}
	if resp.Preference["do_not_disturb_start"] != "22:00" {
		t.Errorf("default dnd start should be 22:00, got %v", resp.Preference["do_not_disturb_start"])
	}
}

func TestGetSettings_Handler_Existing(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	// 先设置自定义偏好
	svc.UpdatePreference(alice.ID, service.UpdatePreferenceInput{MatchNotify: notifBoolPtr(false)})
	w := doNotifJSON(t, r, http.MethodGet, "/api/v1/notifications/settings", alice.ID, "", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Preference map[string]interface{} `json:"preference"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Preference["match_notify"] != false {
		t.Errorf("match_notify should be false, got %v", resp.Preference["match_notify"])
	}
}

// ===== UpdateSettings =====

func TestUpdateSettings_Handler_Success(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/settings", alice.ID, "k1",
		gin.H{
			"message_notify":       false,
			"do_not_disturb_start": "23:00",
			"do_not_disturb_end":   "07:00",
		})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Preference map[string]interface{} `json:"preference"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Preference["message_notify"] != false {
		t.Errorf("message_notify should be false")
	}
	if resp.Preference["do_not_disturb_start"] != "23:00" {
		t.Errorf("dnd start=%v", resp.Preference["do_not_disturb_start"])
	}
}

func TestUpdateSettings_Handler_PartialUpdate(t *testing.T) {
	r, svc, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	svc.UpdatePreference(alice.ID, service.UpdatePreferenceInput{MatchNotify: notifBoolPtr(false)})
	// 部分更新：只改 SystemNotify，MatchNotify 应保持 false
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/settings", alice.ID, "k1",
		gin.H{"system_notify": false})
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Preference map[string]interface{} `json:"preference"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Preference["match_notify"] != false {
		t.Errorf("match_notify should remain false (partial update)")
	}
	if resp.Preference["system_notify"] != false {
		t.Errorf("system_notify should be false")
	}
}

func TestUpdateSettings_Handler_InvalidDNDFormat(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/settings", alice.ID, "k1",
		gin.H{"do_not_disturb_start": "invalid"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code mismatch")
	}
}

// ===== RegisterPushToken =====

func TestRegisterPushToken_Handler_Success(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "k1",
		gin.H{"token": "tok_1", "platform": "ios"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		PushToken map[string]interface{} `json:"push_token"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.PushToken["token"] != "tok_1" {
		t.Errorf("token=%v", resp.PushToken["token"])
	}
	if resp.PushToken["platform"] != "ios" {
		t.Errorf("platform=%v", resp.PushToken["platform"])
	}
}

func TestRegisterPushToken_Handler_Idempotent(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	// 第一次
	w1 := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "k-idem",
		gin.H{"token": "tok_same", "platform": "ios"})
	if w1.Code != http.StatusCreated {
		t.Fatalf("first expected 201, got %d", w1.Code)
	}
	var resp1 struct {
		PushToken map[string]interface{} `json:"push_token"`
	}
	_ = json.Unmarshal(w1.Body.Bytes(), &resp1)
	// 第二次同 token 不同幂等键 -> 返回原 token（业务幂等，硬规则#45）
	w2 := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "k-idem-2",
		gin.H{"token": "tok_same", "platform": "android"})
	if w2.Code != http.StatusCreated {
		t.Fatalf("idempotent expected 201, got %d", w2.Code)
	}
	var resp2 struct {
		PushToken map[string]interface{} `json:"push_token"`
	}
	_ = json.Unmarshal(w2.Body.Bytes(), &resp2)
	if resp1.PushToken["id"] != resp2.PushToken["id"] {
		t.Errorf("same token should return same PushToken id")
	}
}

func TestRegisterPushToken_Handler_NoIdempKey(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "",
		gin.H{"token": "tok_1", "platform": "ios"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "INVALID_IDEMPOTENCY_KEY" {
		t.Errorf("code mismatch")
	}
}

func TestRegisterPushToken_Handler_InvalidPlatform(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "k1",
		gin.H{"token": "tok_1", "platform": "web"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "VALIDATION_ERROR" {
		t.Errorf("code mismatch")
	}
}

func TestRegisterPushToken_Handler_MissingField(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPost, "/api/v1/notifications/register-push-token", alice.ID, "k1",
		gin.H{"token": "tok_1"}) // 缺 platform
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

// ===== 请求追踪 =====

func TestNotificationHandler_ErrorContainsRequestID(t *testing.T) {
	r, _, userRepo, _ := newNotifTestRouter(t, true)
	alice := registerTestUser(t, userRepo, "爱丽丝")
	w := doNotifJSON(t, r, http.MethodPut, "/api/v1/notifications/n_none/read", alice.ID, "k1", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
