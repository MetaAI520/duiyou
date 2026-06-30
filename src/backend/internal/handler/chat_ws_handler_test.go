package handler

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

// makeToken 生成测试用 JWT。
func makeToken(t *testing.T, secret, userID string) string {
	t.Helper()
	token, err := middleware.GenerateToken(secret, userID, time.Hour)
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}
	return token
}

// newWSHandler 构建测试用 WebSocket handler。
func newWSHandler(t *testing.T, flagsOn bool) (*ChatWSHandler, *service.ChatService, *repository.MemoryChatRepo) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	repo := repository.NewMemoryChatRepo()
	svc := service.NewChatService(repo)
	flags := &featureflags.Flags{}
	flags.Set("chat_system", flagsOn)
	h := NewChatWSHandler(svc, testSecret, flags)
	return h, svc, repo
}

// newWSServer 构建测试 WebSocket 服务器，返回 server 和 handler。
func newWSServer(t *testing.T, flagsOn bool) (*httptest.Server, *ChatWSHandler, *service.ChatService) {
	t.Helper()
	h, svc, _ := newWSHandler(t, flagsOn)
	r := gin.New()
	r.Use(middleware.RequestID())
	r.GET("/api/v1/ws/chat", h.HandleWS)
	server := httptest.NewServer(r)
	t.Cleanup(server.Close)
	return server, h, svc
}

// wsURL 将 http URL 转为 ws URL。
func wsURL(httpURL, token string) string {
	return "ws" + strings.TrimPrefix(httpURL, "http") + "/api/v1/ws/chat?token=" + token
}

// dialWS 连接 WebSocket。
func dialWS(t *testing.T, server *httptest.Server, token string) *websocket.Conn {
	t.Helper()
	dialer := websocket.Dialer{HandshakeTimeout: 2 * time.Second}
	conn, _, err := dialer.Dial(wsURL(server.URL, token), nil)
	if err != nil {
		t.Fatalf("dial ws failed: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// readWS 读取一条 WebSocket 消息（带超时）。
func readWS(t *testing.T, conn *websocket.Conn) wsMessage {
	t.Helper()
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, data, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("read ws failed: %v", err)
	}
	var msg wsMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		t.Fatalf("unmarshal ws message: %v", err)
	}
	return msg
}

// sendWS 发送 WebSocket 消息。
func sendWS(t *testing.T, conn *websocket.Conn, msg wsMessage) {
	t.Helper()
	data, _ := json.Marshal(msg)
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
		t.Fatalf("write ws failed: %v", err)
	}
}

// ===== Hub 单元测试 =====

func TestHub_RegisterAndHasUser(t *testing.T) {
	hub := NewHub()
	c := &Client{userID: "u_a", send: make(chan []byte, wsSendBufSize), hub: hub}
	hub.Register("u_a", c)
	if !hub.HasUser("u_a") {
		t.Error("u_a should be online after register")
	}
	if hub.OnlineCount() != 1 {
		t.Errorf("online count=%d, want 1", hub.OnlineCount())
	}
}

func TestHub_Unregister_RemovesUser(t *testing.T) {
	hub := NewHub()
	c := &Client{userID: "u_a", send: make(chan []byte, wsSendBufSize), hub: hub}
	hub.Register("u_a", c)
	hub.Unregister("u_a", c)
	if hub.HasUser("u_a") {
		t.Error("u_a should be offline after unregister")
	}
	if hub.OnlineCount() != 0 {
		t.Errorf("online count=%d, want 0", hub.OnlineCount())
	}
}

func TestHub_SendToUser_Online_Receives(t *testing.T) {
	hub := NewHub()
	c := &Client{send: make(chan []byte, wsSendBufSize), hub: hub}
	hub.Register("u_a", c)
	hub.SendToUser("u_a", []byte("hello"))
	select {
	case msg := <-c.send:
		if string(msg) != "hello" {
			t.Errorf("msg=%s, want hello", string(msg))
		}
	case <-time.After(time.Second):
		t.Error("timeout waiting for message (should receive)")
	}
}

func TestHub_SendToUser_Offline_NoError(t *testing.T) {
	hub := NewHub()
	// 离线用户，SendToUser 应无副作用不阻塞
	hub.SendToUser("u_offline", []byte("hello"))
}

func TestHub_MultipleConnections_SameUser(t *testing.T) {
	hub := NewHub()
	c1 := &Client{send: make(chan []byte, wsSendBufSize), hub: hub}
	c2 := &Client{send: make(chan []byte, wsSendBufSize), hub: hub}
	hub.Register("u_a", c1)
	hub.Register("u_a", c2)
	hub.SendToUser("u_a", []byte("broadcast"))
	// 两个连接都应收到
	for i, c := range []*Client{c1, c2} {
		select {
		case msg := <-c.send:
			if string(msg) != "broadcast" {
				t.Errorf("conn%d msg=%s", i, string(msg))
			}
		case <-time.After(time.Second):
			t.Errorf("conn%d timeout", i)
		}
	}
}

// ===== Authenticate =====

func TestAuthenticate_ValidToken(t *testing.T) {
	h, _, _ := newWSHandler(t, true)
	token := makeToken(t, testSecret, "u_a")
	uid, err := h.Authenticate(token)
	if err != nil {
		t.Fatalf("auth failed: %v", err)
	}
	if uid != "u_a" {
		t.Errorf("uid=%s, want u_a", uid)
	}
}

func TestAuthenticate_EmptyToken(t *testing.T) {
	h, _, _ := newWSHandler(t, true)
	_, err := h.Authenticate("")
	if err == nil {
		t.Error("expected error for empty token")
	}
}

func TestAuthenticate_InvalidToken(t *testing.T) {
	h, _, _ := newWSHandler(t, true)
	_, err := h.Authenticate("invalid.token.here")
	if err == nil {
		t.Error("expected error for invalid token")
	}
}

func TestAuthenticate_WrongSecret(t *testing.T) {
	h, _, _ := newWSHandler(t, true)
	token := makeToken(t, "wrong-secret", "u_a")
	_, err := h.Authenticate(token)
	if err == nil {
		t.Error("expected error for token signed with wrong secret")
	}
}

// ===== HandleWS HTTP 层 =====

func TestHandleWS_FeatureFlagOff_Returns501(t *testing.T) {
	server, _, _ := newWSServer(t, false)
	// Feature Flag 关闭时，连接应被拒绝（HTTP 501，非 WebSocket 升级）
	dialer := websocket.Dialer{}
	_, resp, err := dialer.Dial(wsURL(server.URL, "any"), nil)
	if err == nil {
		t.Fatal("expected dial to fail when feature flag off")
	}
	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.StatusCode != 501 {
		t.Errorf("status=%d, want 501", resp.StatusCode)
	}
}

func TestHandleWS_NoToken_Returns401(t *testing.T) {
	server, _, _ := newWSServer(t, true)
	// 无 token，连接应被拒绝（HTTP 401）
	dialer := websocket.Dialer{}
	_, resp, err := dialer.Dial(wsURL(server.URL, ""), nil)
	if err == nil {
		t.Fatal("expected dial to fail without token")
	}
	if resp == nil {
		t.Fatal("expected response")
	}
	if resp.StatusCode != 401 {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

func TestHandleWS_InvalidToken_Returns401(t *testing.T) {
	server, _, _ := newWSServer(t, true)
	dialer := websocket.Dialer{}
	_, resp, err := dialer.Dial(wsURL(server.URL, "invalid.token"), nil)
	if err == nil {
		t.Fatal("expected dial to fail with invalid token")
	}
	if resp.StatusCode != 401 {
		t.Errorf("status=%d, want 401", resp.StatusCode)
	}
}

// ===== 完整 WebSocket 流程测试 =====

func TestHandleWS_Connect_Success(t *testing.T) {
	server, _, _ := newWSServer(t, true)
	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()
	// 连接成功，可发送 ping
	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
		t.Fatalf("ping failed: %v", err)
	}
}

func TestHandleWS_SendMessage_ReceiveAck(t *testing.T) {
	server, _, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()

	payload, _ := json.Marshal(wsSendPayload{
		ConversationID: conv.ID,
		Content:        "hello via ws",
		ContentType:    model.ContentTypeText,
	})
	sendWS(t, conn, wsMessage{Type: wsTypeSend, Payload: payload})

	ack := readWS(t, conn)
	if ack.Type != wsTypeAck {
		t.Errorf("ack type=%s, want %s", ack.Type, wsTypeAck)
	}
	var ackP wsAckPayload
	_ = json.Unmarshal(ack.Payload, &ackP)
	if ackP.Event != "sent" {
		t.Errorf("ack event=%s, want sent", ackP.Event)
	}
	if ackP.MessageID == "" {
		t.Error("ack message_id should not be empty")
	}
}

func TestHandleWS_SendMessage_PushToRecipient(t *testing.T) {
	server, h, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	// u_b 先连接（接收方）
	tokenB := makeToken(t, testSecret, "u_b")
	connB := dialWS(t, server, tokenB)
	defer connB.Close()
	// 确认 u_b 在线
	_ = h // hub registered on connect
	// u_a 连接并发送消息
	tokenA := makeToken(t, testSecret, "u_a")
	connA := dialWS(t, server, tokenA)
	defer connA.Close()

	payload, _ := json.Marshal(wsSendPayload{
		ConversationID: conv.ID,
		Content:        "push me",
	})
	sendWS(t, connA, wsMessage{Type: wsTypeSend, Payload: payload})

	// u_a 收到 ack
	_ = readWS(t, connA)

	// u_b 应收到 message 推送
	pushed := readWS(t, connB)
	if pushed.Type != wsTypeMessage {
		t.Errorf("push type=%s, want %s", pushed.Type, wsTypeMessage)
	}
	var msg model.Message
	if err := json.Unmarshal(pushed.Payload, &msg); err != nil {
		t.Fatalf("unmarshal pushed message: %v", err)
	}
	if msg.Content != "push me" {
		t.Errorf("pushed content=%s, want 'push me'", msg.Content)
	}
	if msg.SenderID != "u_a" {
		t.Errorf("pushed sender=%s, want u_a", msg.SenderID)
	}
}

func TestHandleWS_MarkRead_ReceiveAck(t *testing.T) {
	server, _, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	_, _ = svc.SendMessage("u_a", conv.ID, "hi", model.ContentTypeText)

	token := makeToken(t, testSecret, "u_b")
	conn := dialWS(t, server, token)
	defer conn.Close()

	payload, _ := json.Marshal(wsReadPayload{ConversationID: conv.ID})
	sendWS(t, conn, wsMessage{Type: wsTypeRead, Payload: payload})

	ack := readWS(t, conn)
	if ack.Type != wsTypeAck {
		t.Errorf("ack type=%s, want %s", ack.Type, wsTypeAck)
	}
	var ackP wsAckPayload
	_ = json.Unmarshal(ack.Payload, &ackP)
	if ackP.Event != "read" {
		t.Errorf("ack event=%s, want read", ackP.Event)
	}
}

func TestHandleWS_RecallMessage_ReceiveAck(t *testing.T) {
	server, _, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "oops", model.ContentTypeText)

	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()

	payload, _ := json.Marshal(wsRecallPayload{MessageID: msg.ID})
	sendWS(t, conn, wsMessage{Type: wsTypeRecall, Payload: payload})

	ack := readWS(t, conn)
	if ack.Type != wsTypeAck {
		t.Errorf("ack type=%s, want %s", ack.Type, wsTypeAck)
	}
}

func TestHandleWS_RecallMessage_Timeout_Error(t *testing.T) {
	server, _, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	msg, _ := svc.SendMessage("u_a", conv.ID, "old", model.ContentTypeText)
	// 模拟超过2分钟
	svc.SetNowFunc(func() time.Time { return msg.CreatedAt.Add(3 * time.Minute) })

	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()

	payload, _ := json.Marshal(wsRecallPayload{MessageID: msg.ID})
	sendWS(t, conn, wsMessage{Type: wsTypeRecall, Payload: payload})

	resp := readWS(t, conn)
	if resp.Type != wsTypeError {
		t.Errorf("type=%s, want %s", resp.Type, wsTypeError)
	}
	var errP wsErrorPayload
	_ = json.Unmarshal(resp.Payload, &errP)
	if errP.Code != "FORBIDDEN" {
		t.Errorf("error code=%s, want FORBIDDEN (AC-17.3 超时)", errP.Code)
	}
}

func TestHandleWS_SendMessage_NotParticipant_Error(t *testing.T) {
	server, _, svc := newWSServer(t, true)
	conv, _ := svc.GetOrCreateConversation("u_a", "u_b", model.ConversationTypeDirect)
	// u_outsider 连接并发送（多租户隔离硬规则#12）
	token := makeToken(t, testSecret, "u_outsider")
	conn := dialWS(t, server, token)
	defer conn.Close()

	payload, _ := json.Marshal(wsSendPayload{
		ConversationID: conv.ID,
		Content:        "hack",
	})
	sendWS(t, conn, wsMessage{Type: wsTypeSend, Payload: payload})

	resp := readWS(t, conn)
	if resp.Type != wsTypeError {
		t.Errorf("type=%s, want %s (多租户隔离)", resp.Type, wsTypeError)
	}
	var errP wsErrorPayload
	_ = json.Unmarshal(resp.Payload, &errP)
	if errP.Code != "FORBIDDEN" {
		t.Errorf("error code=%s, want FORBIDDEN", errP.Code)
	}
}

func TestHandleWS_UnknownType_Error(t *testing.T) {
	server, _, _ := newWSServer(t, true)
	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()

	sendWS(t, conn, wsMessage{Type: "unknown_type", Payload: toJSON("")})

	resp := readWS(t, conn)
	if resp.Type != wsTypeError {
		t.Errorf("type=%s, want %s", resp.Type, wsTypeError)
	}
	var errP wsErrorPayload
	_ = json.Unmarshal(resp.Payload, &errP)
	if errP.Code != "UNKNOWN_TYPE" {
		t.Errorf("error code=%s, want UNKNOWN_TYPE", errP.Code)
	}
}

func TestHandleWS_InvalidJSON_Error(t *testing.T) {
	server, _, _ := newWSServer(t, true)
	token := makeToken(t, testSecret, "u_a")
	conn := dialWS(t, server, token)
	defer conn.Close()

	_ = conn.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_ = conn.WriteMessage(websocket.TextMessage, []byte("{invalid json"))

	resp := readWS(t, conn)
	if resp.Type != wsTypeError {
		t.Errorf("type=%s, want %s", resp.Type, wsTypeError)
	}
	var errP wsErrorPayload
	_ = json.Unmarshal(resp.Payload, &errP)
	if errP.Code != "INVALID_FORMAT" {
		t.Errorf("error code=%s, want INVALID_FORMAT", errP.Code)
	}
}

// 验证 Claims 解析（JWT 类型校验）
func TestHandleWS_TokenWithWrongSigningMethod_Rejected(t *testing.T) {
	h, _, _ := newWSHandler(t, true)
	// 用 RS256 签名的 token（但 handler 期望 HS256）
	claims := &middleware.Claims{
		UserID: "u_a",
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodNone, claims)
	tokenStr, _ := token.SignedString(nil)
	_, err := h.Authenticate(tokenStr)
	if err == nil {
		t.Error("token with none signing method should be rejected")
	}
}
