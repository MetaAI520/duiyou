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

// newChatTestRouter 构建聊天测试路由。认证通过 X-Test-User-ID 头注入（跳过JWT）。
func newChatTestRouter(t *testing.T, flagsOn bool) (*gin.Engine, *service.ChatService, *repository.MemoryChatRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.NewMemoryChatRepo()
	svc := service.NewChatService(repo)
	flags := &featureflags.Flags{}
	flags.Set("chat_system", flagsOn)
	h := NewChatHandler(svc, flags)

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(func(c *gin.Context) {
		if uid := c.GetHeader("X-Test-User-ID"); uid != "" {
			c.Set(middleware.ContextKeyUserID, uid)
		}
		c.Next()
	})
	r.POST("/api/v1/messages", h.SendMessage)
	r.GET("/api/v1/conversations", h.ListConversations)
	r.GET("/api/v1/conversations/:id/messages", h.ListMessages)
	r.DELETE("/api/v1/messages/:id", h.RecallMessage)
	r.PUT("/api/v1/conversations/:id/read", h.MarkRead)
	return r, svc, repo
}

// doChat 发起聊天HTTP请求。userID非空时注入 X-Test-User-ID 头。
func doChat(t *testing.T, r *gin.Engine, method, path, userID string, body interface{}) *httptest.ResponseRecorder {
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
	req.Header.Set("Idempotency-Key", "chat-"+path+"-"+method+"-"+userID)
	if userID != "" {
		req.Header.Set("X-Test-User-ID", userID)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// ===== Feature Flag =====

func TestChatSendMessage_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newChatTestRouter(t, false)
	w := doChat(t, r, http.MethodPost, "/api/v1/messages", "u_a",
		gin.H{"conversation_id": "c_1", "content": "hi"})
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
	m := decodeErr(t, w)
	if m["code"] != "FEATURE_DISABLED" {
		t.Errorf("code=%s, want FEATURE_DISABLED", m["code"])
	}
}

func TestChatListConversations_FeatureFlagOff_Returns501(t *testing.T) {
	r, _, _ := newChatTestRouter(t, false)
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations", "u_a", nil)
	if w.Code != http.StatusNotImplemented {
		t.Fatalf("expected 501, got %d", w.Code)
	}
}

// ===== SendMessage =====

func TestChatSendMessage_Success(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	w := doChat(t, r, http.MethodPost, "/api/v1/messages", "u_a",
		gin.H{"conversation_id": conv.ID, "content": "hello"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Message map[string]interface{} `json:"message"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Message["content"] != "hello" {
		t.Errorf("content=%v, want hello", resp.Message["content"])
	}
}

func TestChatSendMessage_DefaultContentTypeText(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	// 不传 content_type，默认应为 text
	w := doChat(t, r, http.MethodPost, "/api/v1/messages", "u_a",
		gin.H{"conversation_id": conv.ID, "content": "hi"})
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
	var resp struct {
		Message map[string]interface{} `json:"message"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Message["content_type"] != "text" {
		t.Errorf("content_type=%v, want text (default)", resp.Message["content_type"])
	}
}

func TestChatSendMessage_MissingFields(t *testing.T) {
	r, _, _ := newChatTestRouter(t, true)
	w := doChat(t, r, http.MethodPost, "/api/v1/messages", "u_a", gin.H{"content": "hi"})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestChatSendMessage_NotParticipant_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	w := doChat(t, r, http.MethodPost, "/api/v1/messages", "u_outsider",
		gin.H{"conversation_id": conv.ID, "content": "hack"})
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 (多租户隔离), got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FORBIDDEN" {
		t.Errorf("code=%s, want FORBIDDEN", decodeErr(t, w)["code"])
	}
}

// ===== ListConversations =====

func TestChatListConversations_Success(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	_, _ = svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.GetOrCreateConversation("u_a", "u_c", model.ConversationTypeDirect)
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Conversations []map[string]interface{} `json:"conversations"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Conversations) != 2 {
		t.Errorf("conversations len=%d, want 2", len(resp.Conversations))
	}
}

func TestChatListConversations_Empty(t *testing.T) {
	r, _, _ := newChatTestRouter(t, true)
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations", "u_nobody", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Conversations []map[string]interface{} `json:"conversations"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Conversations) != 0 {
		t.Errorf("conversations len=%d, want 0", len(resp.Conversations))
	}
}

// ===== ListMessages =====

func TestChatListMessages_Success(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "msg1", model.ContentTypeText)
	_, _ = svc.SendMessage("u_b", conv.ID, "msg2", model.ContentTypeText)
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations/"+conv.ID+"/messages", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	var resp struct {
		Messages []map[string]interface{} `json:"messages"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Messages) != 2 {
		t.Errorf("messages len=%d, want 2", len(resp.Messages))
	}
	// 倒序：msg2 在前
	if resp.Messages[0]["content"] != "msg2" {
		t.Errorf("first=%v, want msg2 (倒序)", resp.Messages[0]["content"])
	}
}

func TestChatListMessages_NotParticipant_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "secret", model.ContentTypeText)
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations/"+conv.ID+"/messages", "u_outsider", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 (多租户隔离), got %d", w.Code)
	}
}

func TestChatListMessages_Pagination(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	for i := 0; i < 5; i++ {
		_, _ = svc.SendMessage("u_a", conv.ID, "msg", model.ContentTypeText)
	}
	w := doChat(t, r, http.MethodGet, "/api/v1/conversations/"+conv.ID+"/messages?limit=2&offset=1", "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp struct {
		Messages []map[string]interface{} `json:"messages"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if len(resp.Messages) != 2 {
		t.Errorf("messages len=%d, want 2 (分页)", len(resp.Messages))
	}
}

// ===== RecallMessage =====

func TestChatRecallMessage_Success(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "oops", model.ContentTypeText)
	w := doChat(t, r, http.MethodDelete, "/api/v1/messages/"+msg.ID, "u_a", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestChatRecallMessage_NotSender_Forbidden(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "secret", model.ContentTypeText)
	w := doChat(t, r, http.MethodDelete, "/api/v1/messages/"+msg.ID, "u_b", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}
	if decodeErr(t, w)["code"] != "FORBIDDEN" {
		t.Errorf("code=%s, want FORBIDDEN", decodeErr(t, w)["code"])
	}
}

func TestChatRecallMessage_After2Minutes_Forbidden(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "old", model.ContentTypeText)
	// 模拟超过2分钟（AC-17.3）
	svc.SetNowFunc(func() time.Time { return msg.CreatedAt.Add(3 * time.Minute) })
	w := doChat(t, r, http.MethodDelete, "/api/v1/messages/"+msg.ID, "u_a", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for timeout recall (AC-17.3), got %d", w.Code)
	}
}

func TestChatRecallMessage_NotFound(t *testing.T) {
	r, _, _ := newChatTestRouter(t, true)
	w := doChat(t, r, http.MethodDelete, "/api/v1/messages/m_nonexistent", "u_a", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ===== MarkRead =====

func TestChatMarkRead_Success(t *testing.T) {
	r, svc, repo := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "hi", model.ContentTypeText)
	w := doChat(t, r, http.MethodPut, "/api/v1/conversations/"+conv.ID+"/read", "u_b", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", w.Code, w.Body.String())
	}
	got, _ := repo.FindConversation(conv.ID)
	if got.GetUnreadCount("u_b") != 0 {
		t.Errorf("u_b unread=%d after markread, want 0 (AC-17.2)", got.GetUnreadCount("u_b"))
	}
}

func TestChatMarkRead_NotParticipant_MultiTenantIsolation(t *testing.T) {
	r, svc, _ := newChatTestRouter(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	w := doChat(t, r, http.MethodPut, "/api/v1/conversations/"+conv.ID+"/read", "u_outsider", nil)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 (多租户隔离), got %d", w.Code)
	}
}

// ===== 请求追踪 =====

func TestChatError_ContainsRequestID(t *testing.T) {
	r, _, _ := newChatTestRouter(t, true)
	w := doChat(t, r, http.MethodDelete, "/api/v1/messages/m_nonexistent", "u_a", nil)
	m := decodeErr(t, w)
	if m["request_id"] == "" {
		t.Error("error response should contain request_id (硬规则#53)")
	}
}
