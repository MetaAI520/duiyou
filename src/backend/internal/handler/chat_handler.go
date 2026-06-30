// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 聊天系统所有端点 behind chat_system feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。幂等键由全局中间件校验（硬规则#45）。
package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/service"
)

// ChatHandler 聊天系统HTTP处理器（HTTP兜底，实时走WebSocket）。
type ChatHandler struct {
	svc   *service.ChatService
	flags *featureflags.Flags
}

// NewChatHandler 创建聊天系统处理器。flags 注入便于测试隔离。
func NewChatHandler(svc *service.ChatService, flags *featureflags.Flags) *ChatHandler {
	return &ChatHandler{svc: svc, flags: flags}
}

// 请求/响应结构
type sendMessageRequest struct {
	ConversationID string `json:"conversation_id" binding:"required"`
	Content        string `json:"content" binding:"required"`
	ContentType    string `json:"content_type,omitempty"` // 默认 text
}

type messageResponse struct {
	Message *model.Message `json:"message"`
}

type messagesResponse struct {
	Messages []*model.Message `json:"messages"`
}

type conversationsResponse struct {
	Conversations []*model.Conversation `json:"conversations"`
}

// checkFlag 检查 chat_system 功能开关（硬规则#10）。未开启返回 501。
func (h *ChatHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled("chat_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "聊天系统未开启",
			"detail":        "chat_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
func (h *ChatHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// parseLimitOffset 解析分页参数。limit<=0 默认50，offset<0 默认0。
func parseLimitOffset(c *gin.Context) (int, int) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// SendMessage POST /api/v1/messages（需JWT+幂等键）
// body: {conversation_id, content, content_type?} → {message}
func (h *ChatHandler) SendMessage(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req sendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	contentType := req.ContentType
	if contentType == "" {
		contentType = model.ContentTypeText
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	msg, err := h.svc.SendMessage(userID, req.ConversationID, req.Content, contentType)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, messageResponse{Message: msg})
}

// ListConversations GET /api/v1/conversations（需JWT）→ {conversations}
func (h *ChatHandler) ListConversations(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	convs, err := h.svc.ListConversations(userID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, conversationsResponse{Conversations: convs})
}

// ListMessages GET /api/v1/conversations/:id/messages（需JWT，分页）
// query: limit, offset → {messages}
func (h *ChatHandler) ListMessages(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	convID := c.Param("id")
	userID := c.GetString(middleware.ContextKeyUserID)
	limit, offset := parseLimitOffset(c)
	msgs, err := h.svc.ListMessages(userID, convID, limit, offset)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, messagesResponse{Messages: msgs})
}

// RecallMessage DELETE /api/v1/messages/:id（需JWT，2min内）
func (h *ChatHandler) RecallMessage(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	messageID := c.Param("id")
	userID := c.GetString(middleware.ContextKeyUserID)
	if err := h.svc.RecallMessage(userID, messageID); err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"recalled": true})
}

// MarkRead PUT /api/v1/conversations/:id/read（需JWT）
func (h *ChatHandler) MarkRead(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	convID := c.Param("id")
	userID := c.GetString(middleware.ContextKeyUserID)
	if err := h.svc.MarkRead(userID, convID); err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"read": true})
}
