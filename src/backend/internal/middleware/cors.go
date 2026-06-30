package middleware

import "github.com/gin-gonic/gin"

// CORS 跨域中间件。MVP阶段允许所有源，生产环境需按域名白名单限制。
// 允许 Idempotency-Key（硬规则#45）和 X-Request-ID 头。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers",
			"Content-Type, Authorization, Idempotency-Key, X-Request-ID")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}
