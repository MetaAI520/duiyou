// Package main Go后端入口。模块化单体，MVP阶段单一服务承载所有业务模块。
package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/config"
	"duiyou/backend/internal/featureflags"
	"duiyou/backend/internal/handler"
	"duiyou/backend/internal/health"
	"duiyou/backend/internal/middleware"
	"duiyou/backend/internal/repository"
	"duiyou/backend/internal/service"
)

func main() {
	cfg := config.Load()

	// 加载 Feature Flag（硬规则#10：所有新功能 behind flag，默认关闭）
	flags := featureflags.Default()
	flags.LoadFromEnv()
	if gin.Mode() == gin.DebugMode {
		flags.Set("user_system", true)
		flags.Set("chat_system", true)          // T09 聊天系统
		flags.Set("profile_system", true)       // T11.3 个人主页
		flags.Set("memory_corridor", true)      // T12 记忆回廊
		flags.Set("relationship_manager", true) // T13 关系管家
		flags.Set("notification_system", true)  // T14.4 通知系统
		flags.Set("feed_system", true)          // T16 动态系统
	}

	// 依赖注入（MVP内存实现，生产环境替换为 PostgreSQL 实现）
	userRepo := repository.NewMemoryUserRepo()
	userSvc := service.NewUserService(userRepo, cfg.JWTSecret, cfg.JWTExpire)
	userH := handler.New(userSvc, flags)

	// 聊天系统依赖注入
	chatRepo := repository.NewMemoryChatRepo()
	chatSvc := service.NewChatService(chatRepo)
	chatH := handler.NewChatHandler(chatSvc, flags)
	chatWSH := handler.NewChatWSHandler(chatSvc, cfg.JWTSecret, flags)

	// 个人主页依赖注入（T11.3：画像可见性+分享卡片，纯确定性，AI轨后续填充SoulPortrait）
	profileRepo := repository.NewMemoryProfileRepo()
	profileSvc := service.NewProfileService(profileRepo, userRepo)
	profileH := handler.NewProfileHandler(profileSvc, flags)

	// 记忆回廊依赖注入（T12：互动节点+里程碑触发，纯确定性，AI轨后续替换模板摘要）
	memoryRepo := repository.NewMemoryMemoryRepo()
	memorySvc := service.NewMemoryService(memoryRepo)
	memoryH := handler.NewMemoryHandler(memorySvc, flags)

	// 关系管家依赖注入（T13：梯度计算/互动提醒/关系建议，纯确定性，AI轨后续替换）
	relRepo := repository.NewMemoryRelationshipRepo()
	relSvc := service.NewRelationshipService(relRepo)
	relH := handler.NewRelationshipHandler(relSvc, flags)

	// 通知系统依赖注入（T14.4：通知生成/列表/已读/偏好/推送Token，纯确定性，AI轨后续替换模板文案）
	notifRepo := repository.NewMemoryNotificationRepo()
	notifSvc := service.NewNotificationService(notifRepo, userRepo)
	notifH := handler.NewNotificationHandler(notifSvc, flags)

	// 动态系统依赖注入（T16.1 发布 + T16.2 策展推荐 + T16.5 互动，MVP确定性策展，AI轨后续替换为人格向量推荐）
	feedRepo := repository.NewMemoryFeedRepo()
	feedSvc := service.NewFeedService(feedRepo, userRepo)
	feedH := handler.NewFeedHandler(feedSvc, flags)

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

	// 公开路由（无需JWT）：注册/登录
	authPub := r.Group("/api/v1/auth")
	{
		authPub.POST("/register", userH.Register)
		authPub.POST("/login", userH.Login)
	}

	// WebSocket 端点（独立于 authSec，自身通过 query param token 认证，ADR-005）
	r.GET("/api/v1/ws/chat", chatWSH.HandleWS)

	// 受保护路由（需JWT）：刷新Token + 个人主页 + 聊天HTTP端点
	authSec := r.Group("/api/v1")
	authSec.Use(middleware.JWTAuth(cfg.JWTSecret))
	{
		authSec.POST("/auth/refresh", userH.Refresh)
		authSec.GET("/profile", userH.GetProfile)
		authSec.PUT("/profile", userH.UpdateProfile)

		// T09 聊天系统 HTTP 端点（WebSocket 兜底）
		authSec.POST("/messages", chatH.SendMessage)
		authSec.GET("/conversations", chatH.ListConversations)
		authSec.GET("/conversations/:id/messages", chatH.ListMessages)
		authSec.DELETE("/messages/:id", chatH.RecallMessage)
		authSec.PUT("/conversations/:id/read", chatH.MarkRead)

		// T13 关系管家 HTTP 端点（specs/20-design.md 3.2 API 契约）
		// 注意：静态路由 reminder/settings 须与参数路由 :uid/gradient 共存，
		// Gin 静态优先匹配，/relationship/reminder/settings 不会被 :uid="reminder" 捕获。
		authSec.GET("/relationship/reminder/settings", relH.GetReminderSettings)
		authSec.PUT("/relationship/reminder/settings", relH.UpdateReminderSettings)
		authSec.GET("/relationship/:uid/gradient", relH.GetGradient)
		authSec.PUT("/relationship/:uid/gradient", relH.AdjustGradient)
		authSec.GET("/relationship/:uid/advice", relH.GetAdvice)

		// T11.3 个人主页 HTTP 端点（specs/20-design.md 3.2 个人主页）
		// GET /profile 已由 T02 注册（自身资料），此处注册他人主页 + 画像可见性 + 分享
		authSec.GET("/profile/:uid", profileH.GetProfile)
		authSec.PUT("/profile/portrait/visibility", profileH.UpdateVisibility)
		authSec.POST("/profile/portrait/share", profileH.CreateShareCard)

		// T12 记忆回廊 HTTP 端点（specs/20-design.md 3.2 记忆回廊）
		// 注意：静态路由 search 须先于参数路由 :uid 注册，Gin 静态优先匹配
		authSec.GET("/memory-corridor/search", memoryH.SearchMemory)
		authSec.GET("/memory-corridor/:uid", memoryH.GetTimeline)
		authSec.GET("/memory-corridor/:uid/highlights", memoryH.ListHighlights)
		authSec.POST("/memory-corridor/:uid/highlights/:id/share", memoryH.ShareHighlight)

		// T14.4 通知系统 HTTP 端点（specs/20-design.md 3.2 通知）
		// 注意：静态路由 read-all/settings/register-push-token 须先于参数路由 :id/read 注册
		authSec.GET("/notifications", notifH.ListNotifications)
		authSec.PUT("/notifications/read-all", notifH.MarkAllRead)
		authSec.GET("/notifications/settings", notifH.GetSettings)
		authSec.PUT("/notifications/settings", notifH.UpdateSettings)
		authSec.POST("/notifications/register-push-token", notifH.RegisterPushToken)
		authSec.PUT("/notifications/:id/read", notifH.MarkRead)

		// T16 动态系统 HTTP 端点（specs/20-design.md 3.2 动态，REQ-0701/0702）
		// T16.1 发布API + T16.2 策展推荐(MVP确定性) + T16.5 互动(点赞/评论)
		authSec.POST("/feed/posts", feedH.CreatePost)
		authSec.GET("/feed", feedH.ListFeed)
		authSec.GET("/feed/posts/:id", feedH.GetPost)
		authSec.DELETE("/feed/posts/:id", feedH.DeletePost)
		authSec.POST("/feed/posts/:id/like", feedH.LikePost)
		authSec.DELETE("/feed/posts/:id/like", feedH.UnlikePost)
		authSec.POST("/feed/posts/:id/comments", feedH.CreateComment)
		authSec.GET("/feed/posts/:id/comments", feedH.ListComments)
	}

	log.Printf("duiyou backend starting on :%s (mode=%s)", cfg.Port, gin.Mode())
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
