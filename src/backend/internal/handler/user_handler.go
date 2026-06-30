// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 所有新功能 behind feature flag（硬规则#10）。错误响应走 apierrors（硬规则#53）。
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

// UserHandler 用户系统HTTP处理器。
type UserHandler struct {
	service *service.UserService
	flags   *featureflags.Flags
}

// New 创建用户系统处理器。flags 注入便于测试隔离（参考 health.Handler 模式）。
func New(svc *service.UserService, flags *featureflags.Flags) *UserHandler {
	return &UserHandler{service: svc, flags: flags}
}

// 请求/响应结构
type registerRequest struct {
	Phone     string `json:"phone" binding:"required"`
	Nickname  string `json:"nickname" binding:"required"`
	BirthDate string `json:"birth_date" binding:"required"`
	SMSCode   string `json:"sms_code" binding:"required"`
}

type loginRequest struct {
	Phone   string `json:"phone" binding:"required"`
	SMSCode string `json:"sms_code" binding:"required"`
}

// updateProfileRequest 所有字段可选（指针），nil 表示不更新（部分更新）。
type updateProfileRequest struct {
	Nickname         *string `json:"nickname,omitempty"`
	AvatarURL        *string `json:"avatar_url,omitempty"`
	AvatarEnabled    *bool   `json:"avatar_enabled,omitempty"`
	PortraitVisible  *bool   `json:"portrait_visible,omitempty"`
	DataCollectionOK *bool   `json:"data_collection_ok,omitempty"`
}

type authResponse struct {
	User  *model.User `json:"user"`
	Token string      `json:"token"`
}

type tokenResponse struct {
	Token string `json:"token"`
}

type userResponse struct {
	User *model.User `json:"user"`
}

// checkFlag 检查 user_system 功能开关（硬规则#10）。未开启返回 501 并中止。
// 注：errors.go 无 501 映射且禁止修改，故直接写结构化响应（保持五字段一致）。
func (h *UserHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled("user_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "用户系统未开启",
			"detail":        "user_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
// *apierrors.APIError 直接 Abort；其他错误包装为 500。
func (h *UserHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// Register POST /api/v1/auth/register
// body: {phone, nickname, birth_date, sms_code} → {user, token}
func (h *UserHandler) Register(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	user, token, err := h.service.Register(req.Phone, req.Nickname, req.BirthDate, req.SMSCode)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, authResponse{User: user, Token: token})
}

// Login POST /api/v1/auth/login
// body: {phone, sms_code} → {user, token}
func (h *UserHandler) Login(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	user, token, err := h.service.Login(req.Phone, req.SMSCode)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, authResponse{User: user, Token: token})
}

// Refresh POST /api/v1/auth/refresh（需JWT）→ {token}
func (h *UserHandler) Refresh(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	token, err := h.service.RefreshToken(userID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, tokenResponse{Token: token})
}

// GetProfile GET /api/v1/profile（需JWT）→ {user}
func (h *UserHandler) GetProfile(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	user, err := h.service.GetProfile(userID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, userResponse{User: user})
}

// UpdateProfile PUT /api/v1/profile（需JWT）
// body: {nickname?, avatar_url?, avatar_enabled?, portrait_visible?, data_collection_ok?} → {user}
func (h *UserHandler) UpdateProfile(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	in := service.UpdateProfileInput{
		Nickname:         req.Nickname,
		AvatarURL:        req.AvatarURL,
		AvatarEnabled:    req.AvatarEnabled,
		PortraitVisible:  req.PortraitVisible,
		DataCollectionOK: req.DataCollectionOK,
	}
	user, err := h.service.UpdateProfile(userID, in)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, userResponse{User: user})
}
