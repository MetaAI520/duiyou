// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 记忆回廊所有端点 behind memory_corridor feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。幂等键由全局中间件校验（硬规则#45）。
// 多租户隔离：viewerID 从 JWT 注入，peerID 从路径参数获取（硬规则#12）。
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

// MemoryHandler 记忆回廊HTTP处理器（4个端点，specs/20-design.md 3.2 记忆回廊部分）。
type MemoryHandler struct {
	svc   *service.MemoryService
	flags *featureflags.Flags
}

// NewMemoryHandler 创建记忆回廊处理器。flags 注入便于测试隔离。
func NewMemoryHandler(svc *service.MemoryService, flags *featureflags.Flags) *MemoryHandler {
	return &MemoryHandler{svc: svc, flags: flags}
}

// 响应结构
type timelineResponse struct {
	Nodes []*model.InteractionNode `json:"nodes"`
}

type highlightsResponse struct {
	Milestones []*model.Milestone `json:"milestones"`
}

type shareHighlightResponse struct {
	Milestone *model.Milestone `json:"milestone"`
}

// checkMemFlag 检查 memory_corridor 功能开关（硬规则#10）。未开启返回 501。
func (h *MemoryHandler) checkMemFlag(c *gin.Context) bool {
	if !h.flags.Enabled("memory_corridor") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "记忆回廊未开启",
			"detail":        "memory_corridor feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleMemErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
func (h *MemoryHandler) handleMemErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// GetTimeline GET /api/v1/memory-corridor/:uid（需JWT）
// 获取与某用户的互动时间线（REQ-1101，AC-29）。仅双方可见（AC-29.4）。
func (h *MemoryHandler) GetTimeline(c *gin.Context) {
	if !h.checkMemFlag(c) {
		return
	}
	viewerID := c.GetString(middleware.ContextKeyUserID)
	peerID := c.Param("uid")
	nodes, err := h.svc.GetTimeline(viewerID, peerID)
	if err != nil {
		h.handleMemErr(c, err)
		return
	}
	c.JSON(http.StatusOK, timelineResponse{Nodes: nodes})
}

// ListHighlights GET /api/v1/memory-corridor/:uid/highlights（需JWT）
// 获取高光回顾列表（REQ-1102，AC-30）。
func (h *MemoryHandler) ListHighlights(c *gin.Context) {
	if !h.checkMemFlag(c) {
		return
	}
	viewerID := c.GetString(middleware.ContextKeyUserID)
	peerID := c.Param("uid")
	ms, err := h.svc.ListHighlights(viewerID, peerID)
	if err != nil {
		h.handleMemErr(c, err)
		return
	}
	c.JSON(http.StatusOK, highlightsResponse{Milestones: ms})
}

// ShareHighlight POST /api/v1/memory-corridor/:uid/highlights/:id/share（需JWT+幂等键）
// 分享高光回顾卡片（REQ-1102，AC-30.3）。幂等：已分享直接返回（硬规则#45）。
func (h *MemoryHandler) ShareHighlight(c *gin.Context) {
	if !h.checkMemFlag(c) {
		return
	}
	viewerID := c.GetString(middleware.ContextKeyUserID)
	peerID := c.Param("uid")
	highlightID := c.Param("id")
	m, err := h.svc.ShareHighlight(viewerID, peerID, highlightID)
	if err != nil {
		h.handleMemErr(c, err)
		return
	}
	c.JSON(http.StatusOK, shareHighlightResponse{Milestone: m})
}

// SearchMemory GET /api/v1/memory-corridor/search?q=查询文本（需JWT）
// 关系记忆检索（REQ-1103，AC-31）。MVP 关键词匹配，AI轨后续支持语义搜索。
func (h *MemoryHandler) SearchMemory(c *gin.Context) {
	if !h.checkMemFlag(c) {
		return
	}
	viewerID := c.GetString(middleware.ContextKeyUserID)
	query := c.Query("q")
	nodes, err := h.svc.SearchMemory(viewerID, query)
	if err != nil {
		h.handleMemErr(c, err)
		return
	}
	c.JSON(http.StatusOK, timelineResponse{Nodes: nodes})
}
