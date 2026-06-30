// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 关系管家所有端点 behind relationship_manager feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。写操作幂等键由全局中间件校验（硬规则#45）。
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	apierrors "duiyou/backend/internal/errors"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/model"
	"duiyou/backend/internal/service"
)

// 关系管家 feature flag 名称（硬规则#10）
const relationshipFlagName = "relationship_manager"

// RelationshipHandler 关系管家HTTP处理器。
// 所有端点校验 JWT 提取的 userID，实现多租户隔离（硬规则#12）。
type RelationshipHandler struct {
	svc   *service.RelationshipService
	flags *featureflags.Flags
}

// NewRelationshipHandler 创建关系管家处理器。flags 注入便于测试隔离。
func NewRelationshipHandler(svc *service.RelationshipService, flags *featureflags.Flags) *RelationshipHandler {
	return &RelationshipHandler{svc: svc, flags: flags}
}

// 请求/响应结构（specs/20-design.md 3.2 API 契约）

type adjustGradientRequest struct {
	Level string  `json:"level" binding:"required"` // stranger|matched|friend|close_friend
	Score float64 `json:"score" binding:"required"` // 0-100
}

type updateReminderSettingsRequest struct {
	Enabled         bool `json:"enabled"`
	CloseFriend3dOn bool `json:"close_friend_3d_on"`
	Friend7dOn      bool `json:"friend_7d_on"`
	Matched14dOn    bool `json:"matched_14d_on"`
}

type gradientResponse struct {
	Gradient *model.RelationshipGradient `json:"gradient"`
}

type adviceResponse struct {
	Advice *service.RelationshipAdvice `json:"advice"`
}

type reminderSettingsResponse struct {
	Settings *model.ReminderSettings `json:"settings"`
}

// checkFlag 检查 relationship_manager 功能开关（硬规则#10）。未开启返回 501。
func (h *RelationshipHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled(relationshipFlagName) {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "关系管家未开启",
			"detail":        "relationship_manager feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
func (h *RelationshipHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// GetGradient GET /api/v1/relationship/:uid/gradient（需JWT）
// 获取当前用户与目标用户的关系梯度。多租户隔离：非参与者返回 NOT_FOUND（硬规则#12）。
func (h *RelationshipHandler) GetGradient(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	targetUserID := c.Param("uid")
	userID := c.GetString(middleware.ContextKeyUserID)
	g, err := h.svc.GetGradient(userID, targetUserID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gradientResponse{Gradient: g})
}

// AdjustGradient PUT /api/v1/relationship/:uid/gradient（需JWT+幂等键）
// 手动调整关系梯度（manual_override=true）。校验 level 合法 + score 0-100。
func (h *RelationshipHandler) AdjustGradient(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req adjustGradientRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	targetUserID := c.Param("uid")
	userID := c.GetString(middleware.ContextKeyUserID)
	g, err := h.svc.AdjustGradient(userID, targetUserID, req.Level, req.Score)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, gradientResponse{Gradient: g})
}

// GetAdvice GET /api/v1/relationship/:uid/advice（需JWT）
// 获取关系建议（MVP模板，AI轨后续替换）。
func (h *RelationshipHandler) GetAdvice(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	targetUserID := c.Param("uid")
	userID := c.GetString(middleware.ContextKeyUserID)
	advice, err := h.svc.GetAdvice(userID, targetUserID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, adviceResponse{Advice: advice})
}

// GetReminderSettings GET /api/v1/relationship/reminder/settings（需JWT）
// 获取当前用户的互动提醒偏好。不存在则创建默认设置。
func (h *RelationshipHandler) GetReminderSettings(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	settings, err := h.svc.GetReminderSettings(userID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, reminderSettingsResponse{Settings: settings})
}

// UpdateReminderSettings PUT /api/v1/relationship/reminder/settings（需JWT+幂等键）
// 更新互动提醒偏好。多租户隔离：settings.UserID 由服务端从 JWT 设定，不接受客户端传入（硬规则#12）。
func (h *RelationshipHandler) UpdateReminderSettings(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req updateReminderSettingsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	// userID 由服务端从 JWT 提取，防止客户端伪造他人设置（多租户隔离硬规则#12）
	settings := &model.ReminderSettings{
		UserID:          userID,
		Enabled:         req.Enabled,
		CloseFriend3dOn: req.CloseFriend3dOn,
		Friend7dOn:      req.Friend7dOn,
		Matched14dOn:    req.Matched14dOn,
	}
	updated, err := h.svc.UpdateReminderSettings(userID, settings)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, reminderSettingsResponse{Settings: updated})
}
