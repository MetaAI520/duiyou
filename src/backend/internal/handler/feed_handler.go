// Package handler 实现HTTP接口层。负责请求绑定→调用service→结构化响应。
// 动态系统所有端点 behind feed_system feature flag（硬规则#10）。
// 错误响应走 apierrors（硬规则#53）。幂等键由全局中间件校验+service层返回原结果（硬规则#45）。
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

// FeedHandler 动态系统HTTP处理器（8个端点，REQ-0701）。
type FeedHandler struct {
	svc   *service.FeedService
	flags *featureflags.Flags
}

// NewFeedHandler 创建动态系统处理器。flags 注入便于测试隔离。
func NewFeedHandler(svc *service.FeedService, flags *featureflags.Flags) *FeedHandler {
	return &FeedHandler{svc: svc, flags: flags}
}

// 请求/响应结构
type createPostRequest struct {
	Content string   `json:"content"`
	Images  []string `json:"images,omitempty"`
}

type createCommentRequest struct {
	Content string `json:"content" binding:"required"`
}

type postResponse struct {
	Post *model.Post `json:"post"`
}

type feedResponse struct {
	Posts []*model.Post `json:"posts"`
}

type commentResponse struct {
	Comment *model.Comment `json:"comment"`
}

type commentsResponse struct {
	Comments []*model.Comment `json:"comments"`
}

// checkFlag 检查 feed_system 功能开关（硬规则#10）。未开启返回 501 并中止。
// 注：errors.go 无 501 映射且禁止修改，故直接写结构化响应（保持五字段一致）。
func (h *FeedHandler) checkFlag(c *gin.Context) bool {
	if !h.flags.Enabled("feed_system") {
		c.AbortWithStatusJSON(http.StatusNotImplemented, gin.H{
			"code":          "FEATURE_DISABLED",
			"message":       "动态系统未开启",
			"detail":        "feed_system feature flag is off",
			"recovery_hint": "请联系管理员开启功能",
			"request_id":    c.GetString("request_id"),
		})
		return false
	}
	return true
}

// handleErr 将 service 错误转为结构化HTTP响应（硬规则#53）。
// *apierrors.APIError 直接 Abort；其他错误包装为 500。
func (h *FeedHandler) handleErr(c *gin.Context, err error) {
	if apiErr, ok := err.(*apierrors.APIError); ok {
		apiErr.Abort(c)
		return
	}
	apierrors.New("INTERNAL_ERROR", "服务异常", err.Error(), "请稍后重试").Abort(c)
}

// parseFeedLimitOffset 解析动态流分页参数。无效值由 service 层兜底为默认值（DefaultFeedLimit=20）。
// 注：chat_handler.go 已有 parseLimitOffset（默认50），此函数保留动态系统默认值逻辑。
func parseFeedLimitOffset(c *gin.Context) (int, int) {
	limit, _ := strconv.Atoi(c.Query("limit"))
	offset, _ := strconv.Atoi(c.Query("offset"))
	return limit, offset
}

// CreatePost POST /api/v1/feed/posts → {post}
// 发布图文动态（最多9张图片，AC-24.3）。需JWT+幂等键（硬规则#45）。
func (h *FeedHandler) CreatePost(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req createPostRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	idempotencyKey := c.GetHeader(middleware.IdempotencyHeader)
	post, err := h.svc.CreatePost(service.CreatePostInput{
		UserID:         userID,
		Content:       req.Content,
		Images:         req.Images,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, postResponse{Post: post})
}

// ListFeed GET /api/v1/feed?sort=ai|time&limit=&offset= → {posts}
// AI策展动态流（默认ai，MVP用热度加权；sort=time 时间序）。
// 多租户隔离：排除当前用户自己的动态（硬规则#12）。
func (h *FeedHandler) ListFeed(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	sortKey := c.Query("sort")
	limit, offset := parseFeedLimitOffset(c)
	posts, err := h.svc.ListFeed(userID, sortKey, limit, offset)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, feedResponse{Posts: posts})
}

// GetPost GET /api/v1/feed/posts/:id → {post}
// 获取单条动态详情。已删除动态返回 404。
func (h *FeedHandler) GetPost(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	postID := c.Param("id")
	post, err := h.svc.GetPost(postID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, postResponse{Post: post})
}

// DeletePost DELETE /api/v1/feed/posts/:id
// 删除自己的动态（软删除）。多租户隔离：只能删除自己的动态（硬规则#12）。
func (h *FeedHandler) DeletePost(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	postID := c.Param("id")
	if err := h.svc.DeletePost(userID, postID); err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusNoContent, nil)
}

// LikePost POST /api/v1/feed/posts/:id/like → {post}
// 点赞（幂等：重复点赞不报错，AC-24.4）。已删除动态不可点赞（约束#6）。
func (h *FeedHandler) LikePost(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	postID := c.Param("id")
	post, err := h.svc.LikePost(userID, postID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, postResponse{Post: post})
}

// UnlikePost DELETE /api/v1/feed/posts/:id/like → {post}
// 取消点赞（幂等：未点赞 no-op）。
func (h *FeedHandler) UnlikePost(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	postID := c.Param("id")
	post, err := h.svc.UnlikePost(userID, postID)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, postResponse{Post: post})
}

// CreateComment POST /api/v1/feed/posts/:id/comments → {comment}
// 评论动态（需幂等键，硬规则#45）。已删除动态不可评论（约束#6）。
func (h *FeedHandler) CreateComment(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	var req createCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apierrors.New("VALIDATION_ERROR", "参数错误", err.Error(), "请检查请求参数").Abort(c)
		return
	}
	userID := c.GetString(middleware.ContextKeyUserID)
	postID := c.Param("id")
	idempotencyKey := c.GetHeader(middleware.IdempotencyHeader)
	comment, err := h.svc.CreateComment(service.CreateCommentInput{
		UserID:         userID,
		PostID:         postID,
		Content:        req.Content,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusCreated, commentResponse{Comment: comment})
}

// ListComments GET /api/v1/feed/posts/:id/comments?limit=&offset= → {comments}
// 获取评论列表（分页，排除已删除评论，按时间倒序）。
func (h *FeedHandler) ListComments(c *gin.Context) {
	if !h.checkFlag(c) {
		return
	}
	postID := c.Param("id")
	limit, offset := parseFeedLimitOffset(c)
	comments, err := h.svc.ListComments(postID, limit, offset)
	if err != nil {
		h.handleErr(c, err)
		return
	}
	c.JSON(http.StatusOK, commentsResponse{Comments: comments})
}
