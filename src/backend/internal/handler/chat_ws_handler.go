// Package handler 实现WebSocket接口层。
// WebSocket 长连接管理 + 消息路由（ADR-005：JWT认证，连接时从 query param token 验证）。
// Hub 模式：维护 user_id → clients 映射，消息广播到目标用户的所有连接。
// 80/20原则：纯确定性，不调用LLM（硬规则P6/P10）。
package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/service"
)

// WebSocket 消息类型
const (
	wsTypeSend    = "send"    // 客户端→服务端：发送消息
	wsTypeRead    = "read"    // 客户端→服务端：标记已读
	wsTypeRecall  = "recall"  // 客户端→服务端：撤回消息
	wsTypeMessage = "message" // 服务端→客户端：推送新消息
	wsTypeAck     = "ack"     // 服务端→客户端：操作确认
	wsTypeError   = "error"   // 服务端→客户端：错误
)

const (
	wsSendBufSize = 16  // 发送缓冲大小
	wsReadLimit   = 8192 // 单条消息最大8KB
)

// wsMessage WebSocket 消息信封
type wsMessage struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload,omitempty"`
}

type wsSendPayload struct {
	ConversationID string `json:"conversation_id"`
	Content        string `json:"content"`
	ContentType    string `json:"content_type,omitempty"`
}

type wsReadPayload struct {
	ConversationID string `json:"conversation_id"`
}

type wsRecallPayload struct {
	MessageID string `json:"message_id"`
}

type wsAckPayload struct {
	Event     string `json:"event"`
	MessageID string `json:"message_id,omitempty"`
}

type wsErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// toJSON 序列化为 json.RawMessage（失败返回 nil）
func toJSON(v interface{}) json.RawMessage {
	data, _ := json.Marshal(v)
	return data
}

// ===== Hub =====

// Hub 维护 user_id → clients 映射，用于消息广播。
// 线程安全，支持一个用户多个连接（多设备）。
type Hub struct {
	mu      sync.RWMutex
	clients map[string]map[*Client]bool
}

// NewHub 创建 Hub。
func NewHub() *Hub {
	return &Hub{clients: map[string]map[*Client]bool{}}
}

// Register 注册客户端连接。
func (h *Hub) Register(userID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.clients[userID] == nil {
		h.clients[userID] = map[*Client]bool{}
	}
	h.clients[userID][c] = true
}

// Unregister 注销客户端连接。
func (h *Hub) Unregister(userID string, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if conns, ok := h.clients[userID]; ok {
		delete(conns, c)
		if len(conns) == 0 {
			delete(h.clients, userID)
		}
	}
}

// SendToUser 发送消息给指定用户的所有连接（非阻塞，缓冲满则丢弃）。
func (h *Hub) SendToUser(userID string, data []byte) {
	h.mu.RLock()
	conns := h.clients[userID]
	// 拷贝 key 避免 long lock
	targets := make([]*Client, 0, len(conns))
	for c := range conns {
		targets = append(targets, c)
	}
	h.mu.RUnlock()
	for _, c := range targets {
		select {
		case c.send <- data:
		default:
			// 发送缓冲满，丢弃（MVP：不阻塞；生产环境应记录告警）
		}
	}
}

// HasUser 用户是否在线（至少一个连接）。
func (h *Hub) HasUser(userID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients[userID]) > 0
}

// OnlineCount 在线用户数（测试/监控用）。
func (h *Hub) OnlineCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// ===== Client =====

// Client 单个 WebSocket 连接。
type Client struct {
	userID  string
	conn    *websocket.Conn
	send    chan []byte
	hub     *Hub
	handler *ChatWSHandler
}

// readPump 读取客户端消息循环。连接断开时清理注册。
func (c *Client) readPump() {
	defer func() {
		c.hub.Unregister(c.userID, c)
		c.conn.Close()
	}()
	c.conn.SetReadLimit(wsReadLimit)
	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
		c.handleMessage(data)
	}
}

// writePump 写入客户端消息循环。
func (c *Client) writePump() {
	defer c.conn.Close()
	for msg := range c.send {
		if err := c.conn.WriteMessage(websocket.TextMessage, msg); err != nil {
			return
		}
	}
	// send channel 关闭，发送关闭帧
	_ = c.conn.WriteMessage(websocket.CloseMessage, []byte{})
}

// handleMessage 处理客户端消息（路由分发）。
func (c *Client) handleMessage(data []byte) {
	var msg wsMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		c.sendError("INVALID_FORMAT", "消息格式错误")
		return
	}
	switch msg.Type {
	case wsTypeSend:
		c.handleSend(msg.Payload)
	case wsTypeRead:
		c.handleRead(msg.Payload)
	case wsTypeRecall:
		c.handleRecall(msg.Payload)
	default:
		c.sendError("UNKNOWN_TYPE", "未知消息类型: "+msg.Type)
	}
}

// handleSend 处理发送消息：持久化 + 推送给会话对方。
func (c *Client) handleSend(payload json.RawMessage) {
	var p wsSendPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		c.sendError("INVALID_PAYLOAD", "发送消息参数错误")
		return
	}
	contentType := p.ContentType
	if contentType == "" {
		contentType = model.ContentTypeText
	}
	msg, err := c.handler.svc.SendMessage(c.userID, p.ConversationID, p.Content, contentType)
	if err != nil {
		c.sendServiceError(err)
		return
	}
	c.sendAck("sent", msg.ID)
	// 推送给会话对方参与者（多租户隔离已在 service 校验）
	conv, err := c.handler.svc.GetConversation(c.userID, p.ConversationID)
	if err != nil {
		return
	}
	pushData, _ := json.Marshal(wsMessage{Type: wsTypeMessage, Payload: toJSON(msg)})
	for _, pid := range conv.Participants {
		if pid != c.userID {
			c.hub.SendToUser(pid, pushData)
		}
	}
}

// handleRead 处理标记已读。
func (c *Client) handleRead(payload json.RawMessage) {
	var p wsReadPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		c.sendError("INVALID_PAYLOAD", "已读参数错误")
		return
	}
	if err := c.handler.svc.MarkRead(c.userID, p.ConversationID); err != nil {
		c.sendServiceError(err)
		return
	}
	c.sendAck("read", "")
}

// handleRecall 处理撤回消息（2分钟内，AC-17.3）。
func (c *Client) handleRecall(payload json.RawMessage) {
	var p wsRecallPayload
	if err := json.Unmarshal(payload, &p); err != nil {
		c.sendError("INVALID_PAYLOAD", "撤回参数错误")
		return
	}
	if err := c.handler.svc.RecallMessage(c.userID, p.MessageID); err != nil {
		c.sendServiceError(err)
		return
	}
	c.sendAck("recalled", p.MessageID)
}

// sendAck 发送操作确认。
func (c *Client) sendAck(event, msgID string) {
	payload, _ := json.Marshal(wsAckPayload{Event: event, MessageID: msgID})
	data, _ := json.Marshal(wsMessage{Type: wsTypeAck, Payload: payload})
	c.safeSend(data)
}

// sendError 发送错误消息。
func (c *Client) sendError(code, message string) {
	payload, _ := json.Marshal(wsErrorPayload{Code: code, Message: message})
	data, _ := json.Marshal(wsMessage{Type: wsTypeError, Payload: payload})
	c.safeSend(data)
}

// sendServiceError 将 service 错误转为 WebSocket 错误消息。
func (c *Client) sendServiceError(err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		c.sendError(apiErr.Code, apiErr.Message)
		return
	}
	c.sendError("INTERNAL_ERROR", "服务异常")
}

// safeSend 非阻塞发送，缓冲满则丢弃。
func (c *Client) safeSend(data []byte) {
	select {
	case c.send <- data:
	default:
	}
}

// ===== ChatWSHandler =====

// ChatWSHandler WebSocket 处理器。
type ChatWSHandler struct {
	upgrader  websocket.Upgrader
	hub       *Hub
	svc       *service.ChatService
	jwtSecret string
	flags     *featureflags.Flags
}

// NewChatWSHandler 创建 WebSocket 处理器。flags 注入便于测试隔离。
func NewChatWSHandler(svc *service.ChatService, jwtSecret string, flags *featureflags.Flags) *ChatWSHandler {
	return &ChatWSHandler{
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true }, // MVP：生产环境需校验 Origin
		},
		hub:       NewHub(),
		svc:       svc,
		jwtSecret: jwtSecret,
		flags:     flags,
	}
}

// Hub 返回 hub 实例（供外部广播/测试用）。
func (h *ChatWSHandler) Hub() *Hub { return h.hub }

// Authenticate 从 JWT token 解析 userID（ADR-005：WebSocket JWT认证）。
func (h *ChatWSHandler) Authenticate(token string) (string, error) {
	if token == "" {
		return "", errors.New("missing token")
	}
	claims := &middleware.Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (interface{}, error) {
		return []byte(h.jwtSecret), nil
	})
	if err != nil || !parsed.Valid {
		return "", errors.New("invalid token")
	}
	return claims.UserID, nil
}

// HandleWS GET /api/v1/ws/chat?token=<jwt>
// 升级 WebSocket 连接，认证失败返回 401，Feature Flag 关闭返回 501。
func (h *ChatWSHandler) HandleWS(c *gin.Context) {
	if !h.flags.Enabled("chat_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "聊天系统未开启",
			"detail":        "chat_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return
	}
	token := c.Query("token")
	userID, err := h.Authenticate(token)
	if err != nil {
		apierrors.New("UNAUTHORIZED", "WebSocket认证失败",
			"token无效或缺失（ADR-005）", "请重新登录获取有效token").Abort(c)
		return
	}
	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		// Upgrade 失败已由 upgrader 写入 HTTP 错误响应
		return
	}
	client := &Client{
		userID:  userID,
		conn:    conn,
		send:    make(chan []byte, wsSendBufSize),
		hub:     h.hub,
		handler: h,
	}
	h.hub.Register(userID, client)
	go client.writePump()
	go client.readPump()
}
