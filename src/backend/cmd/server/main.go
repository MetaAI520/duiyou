// Package main Go后端入口。模块化单体，MVP阶段单一服务承载所有业务模块。
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/config"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/health"
	"duiyou/backend/internal/middleware"
)

func main() {
	cfg := config.Load()

	// 加载 Feature Flag（硬规则#10：所有新功能 behind flag，默认关闭）
	flags := featureflags.Default()
	flags.LoadFromEnv()
	if gin.Mode() == gin.DebugMode {
		flags.Set("user_system", true)
	}

	r := gin.Default()

	// 全局中间件（顺序：RequestID -> CORS -> 限流 -> 幂等键）
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())
	rateLimiter := middleware.NewRateLimiter(100, 200) // 100/s 补充，桶200
	r.Use(rateLimiter.Limit(func(c *gin.Context) string {
		return c.ClientIP() // 全局按IP限流，业务路由组再加用户级限流
	}))
	r.Use(middleware.NewIdempotency().Handle()) // 写操作幂等键（硬规则#45）

	// 健康检查（无需认证，硬规则：健康检查不可被认证拦截）
	healthHandler := health.New(flags)
	r.GET("/api/v1/health", healthHandler.Health)

	// API v1 路由组（需要JWT认证的业务接口，后续Task注册）
	// apiV1 := r.Group("/api/v1")
	// apiV1.Use(middleware.JWTAuth(cfg.JWTSecret))

	log.Printf("duiyou backend starting on :%s (mode=%s)", cfg.Port, gin.Mode())
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
