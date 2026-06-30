// Package main Go后端入口。模块化单体，MVP阶段单一服务承载所有业务模块。
// 后续按 blueprint.yaml 拆分为微服务。
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/config"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/health"
)

func main() {
	cfg := config.Load()

	// 加载 Feature Flag（硬规则#10：所有新功能 behind flag，默认关闭）
	flags := featureflags.Default()
	flags.LoadFromEnv()

	// 开发模式默认开启核心开关，生产环境通过 DUYOU_FF_<NAME>=true 显式启用
	if gin.Mode() == gin.DebugMode {
		flags.Set("user_system", true)
	}

	r := gin.Default()

	// 健康检查（无需认证，硬规则：健康检查不可被认证拦截）
	healthHandler := health.New(flags)
	r.GET("/api/v1/health", healthHandler.Health)

	log.Printf("duiyou backend starting on :%s (mode=%s)", cfg.Port, gin.Mode())
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
