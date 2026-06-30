// Package health 提供服务健康检查端点。
package health

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/featureflags"
)

// Version 服务版本
const Version = "0.1.0"

// Handler 健康检查处理器
type Handler struct {
	flags *featureflags.Flags
}

// New 创建健康检查处理器。传入独立的 flags 实例便于测试隔离。
func New(f *featureflags.Flags) *Handler {
	return &Handler{flags: f}
}

// Health GET /api/v1/health
// 返回服务运行状态与功能开关快照。无需认证（硬规则：健康检查不可被认证拦截）。
func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"version": Version,
		"flags": gin.H{
			"user_system":     h.flags.Enabled("user_system"),
			"chat_system":     h.flags.Enabled("chat_system"),
			"feed_system":     h.flags.Enabled("feed_system"),
			"memory_corridor": h.flags.Enabled("memory_corridor"),
			"relationship":    h.flags.Enabled("relationship"),
			"notification":   h.flags.Enabled("notification"),
		},
	})
}
