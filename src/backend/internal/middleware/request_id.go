// Package middleware 提供HTTP中间件。
package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestIDHeader HTTP头名称
const RequestIDHeader = "X-Request-ID"

// RequestIDKey gin.Context 存储键
const RequestIDKey = "request_id"

// RequestID 为每个请求生成唯一追踪ID。
// 若客户端传入 X-Request-ID 则复用（支持全链路追踪），否则生成 req_<uuid>。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		rid := c.GetHeader(RequestIDHeader)
		if rid == "" {
			rid = "req_" + uuid.NewString()
		}
		c.Set(RequestIDKey, rid)
		c.Header(RequestIDHeader, rid)
		c.Next()
	}
}
