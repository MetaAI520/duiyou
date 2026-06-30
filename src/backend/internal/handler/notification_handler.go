// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 通知系统所有端点 behind notification_system feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。幂等键由全局中间件校验+service层返回原结果（硬规则#45）。
// 多租户隔离：所有查询强制带 user_id（硬规则#12），从 JWT context 提取。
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

// NotificationHandler 通知系统HTTP处理器。
type NotificationHandler struct {
	svc   *service.NotificationService
	flags *featureflags.Flags
}

// NewNotificationHandler 创建通知系统处理器。flags 注入便于测试隔离。
func NewNotificationHandler(svc *service.NotificationService, flags *featureflags.Flags) *NotificationHandler {
	return &NotificationHandler{svc: svc, flags: flags}
}

// 请求/响应结构
type updatePreferenceRequest struct {
	MessageNotify      *bool   `json:"message_notify,omitempty"`
	MatchNotify        *bool   `json:"match_notify,omitempty"`
	InteractionNotify  *bool   `json:"interaction_notify,omitempty"`
	SystemNotify       *bool   `json:"system_notify,omitempty"`
	DoNotDisturbStart  *string `json:"do_not_disturb_start,omitempty"`
	DoNotDisturbEnd    *string `json:"do_not_disturb_end,omitempty"`
}

type registerPushTokenRequest struct {
	Token    string `json:"token" binding:"required"`
	Platform string `json:"platform" binding:"required"`
}

type listNotificationsResponse struct {
	Notifications []*model.Notification `json:"notifications"`
	UnreadCount   int                   `json:"unread_count"`
}

type preferenceResponse struct {
	Preference *model.NotificationPreference `json:"preference"`
}

type pushTokenResponse struct {
	PushToken *model.PushToken `json:"push_token"`
}

// okResponse 通用成功响应（用于无返回体的端点）。
type okResponse struct {
	OK bool `json:"ok"`
}

// checkFlag 检查 notification_system 功能开关（硬规则#10）。未开启返回 501 并中止。
// 注：errors.go 无 501 映射且禁止修改，故直接写结构化响应（保持五字段一致）。
func (h *NotificationHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled("notification_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "通知系统未开启",
			"detail":        "notification_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
func (h *NotificationHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// ListNotifications GET /api/v1/notifications?type=all|message|match|interaction|system&limit=&offset=
// 多租户隔离：从 JWT context 提取 user_id（硬规则#12）。
func (h *NotificationHandler) ListNotifications(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	filterType := c.DefaultQuery("type", "all")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "0"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	list, unread, err := h.svc.ListNotifications(userID, filterType, limit, offset)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	if list == nil {
		list = []*model.Notification{} // JSON 一致性：空数组而非 null
	}
	c.JSON(http.StatusOK, listNotificationsResponse{Notifications: list, UnreadCount: unread})
}

// MarkRead PUT /api/v1/notifications/:id/read
// 多租户隔离：跨用户标记返回 404（硬规则#12）。
func (h *NotificationHandler) MarkRead(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	id := c.Param("id")
	if err := h.svc.MarkRead(userID, id); err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, okResponse{OK: true})
}

// MarkAllRead PUT /api/v1/notifications/read-all
func (h *NotificationHandler) MarkAllRead(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	if err := h.svc.MarkAllRead(userID); err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, okResponse{OK: true})
}

// GetSettings GET /api/v1/notifications/settings
// 不存在偏好时返回默认偏好（AC-35.2/35.3 默认值）。
func (h *NotificationHandler) GetSettings(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	pref, err := h.svc.GetPreference(userID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, preferenceResponse{Preference: pref})
}

// UpdateSettings PUT /api/v1/notifications/settings
// body: {message_notify?, match_notify?, interaction_notify?, system_notify?, do_not_disturb_start?, do_not_disturb_end?}
// nil 字段不更新（部分更新）。不存在偏好时创建默认后更新。
func (h *NotificationHandler) UpdateSettings(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req updatePreferenceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	in := service.UpdatePreferenceInput{
		MessageNotify:     req.MessageNotify,
		MatchNotify:       req.MatchNotify,
		InteractionNotify: req.InteractionNotify,
		SystemNotify:      req.SystemNotify,
		DoNotDisturbStart: req.DoNotDisturbStart,
		DoNotDisturbEnd:   req.DoNotDisturbEnd,
	}
	pref, err := h.svc.UpdatePreference(userID, in)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, preferenceResponse{Preference: pref})
}

// RegisterPushToken POST /api/v1/notifications/register-push-token
// 幂等（硬规则#45）：从 Idempotency-Key 头提取，相同键或相同 (userID, token) 返回原 PushToken。
// body: {token, platform: ios|android}
func (h *NotificationHandler) RegisterPushToken(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req registerPushTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	// 幂等键由全局 idempotency 中间件强制非空（硬规则#45）；
	// 此处兜底提取，service 层再次校验非空（防御性深度）。
	idempotencyKey := c.GetHeader(middleware.IdempotencyHeader)
	pt, err := h.svc.RegisterPushToken(userID, req.Token, req.Platform, idempotencyKey)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, pushTokenResponse{PushToken: pt})
}
