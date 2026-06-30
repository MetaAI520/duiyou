// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 个人主页系统所有端点 behind profile_system feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。幂等键由全局中间件校验+service层返回原结果（硬规则#45）。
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

// ProfileHandler 个人主页系统HTTP处理器。
type ProfileHandler struct {
	svc   *service.ProfileService
	flags *featureflags.Flags
}

// NewProfileHandler 创建个人主页系统处理器。flags 注入便于测试隔离。
func NewProfileHandler(svc *service.ProfileService, flags *featureflags.Flags) *ProfileHandler {
	return &ProfileHandler{svc: svc, flags: flags}
}

// 请求/响应结构
type updateVisibilityRequest struct {
	Visibility string `json:"visibility" binding:"required"`
}

type profileResponse struct {
	Profile *service.ProfileView `json:"profile"`
}

type userProfileResponse struct {
	Profile *model.UserProfile `json:"profile"`
}

type shareCardResponse struct {
	ShareCard *model.ShareCard `json:"share_card"`
}

// checkFlag 检查 profile_system 功能开关（硬规则#10）。未开启返回 501 并中止。
// 注：errors.go 无 501 映射且禁止修改，故直接写结构化响应（保持五字段一致）。
func (h *ProfileHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled("profile_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "个人主页系统未开启",
			"detail":        "profile_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
// *apierrors.APIError 直接 Abort；其他错误包装为 500。
func (h *ProfileHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// GetProfile GET /api/v1/profile/:uid → {profile}
// 多租户隔离：viewerID != :uid 时按对方 PortraitVisibility 过滤画像字段（硬规则#12）。
// :uid == "me" 时取当前登录用户（友好支持）。
func (h *ProfileHandler) GetProfile(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	viewerID := c.GetString(middleware.ContextKeyUserID)
	targetUID := c.Param("uid")
	if targetUID == "" || targetUID == "me" {
		targetUID = viewerID
	}
	view, err := h.svc.GetProfile(viewerID, targetUID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, profileResponse{Profile: view})
}

// UpdateVisibility PUT /api/v1/profile/portrait/visibility → {profile}
// body: {visibility: public|friends_only|private}
// 多租户隔离：仅本人可设置自己的画像可见性（硬规则#12）。
func (h *ProfileHandler) UpdateVisibility(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req updateVisibilityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	profile, err := h.svc.UpdatePortraitVisibility(userID, req.Visibility)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, userProfileResponse{Profile: profile})
}

// CreateShareCard POST /api/v1/profile/portrait/share → {share_card}
// 幂等（硬规则#45）：从 Idempotency-Key 头提取，相同键返回原 ShareCard。
// 返回 tracking_code + image_url 占位（T11.3 不渲染真实图片，AI轨/前端后续填充）。
func (h *ProfileHandler) CreateShareCard(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	// 幂等键由全局 idempotency 中间件强制非空（硬规则#45）；
	// 此处兜底提取，service 层再次校验非空（防御性深度）。
	idempotencyKey := c.GetHeader(middleware.IdempotencyHeader)
	sc, err := h.svc.CreateShareCard(userID, idempotencyKey)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, shareCardResponse{ShareCard: sc})
}
