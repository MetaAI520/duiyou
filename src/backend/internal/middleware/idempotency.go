package middleware

import (
	"sync"

	"github.com/gin-gonic/gin"

	apierrors "duiyou/backend/internal/errors"
)

// IdempotencyHeader 幂等键请求头（硬规则#45）
const IdempotencyHeader = "Idempotency-Key"

// Idempotency 幂等键中间件（硬规则#45）。
// 写操作（POST/PUT/DELETE）必须携带 Idempotency-Key，相同键的重复请求返回 409。
// MVP阶段内存缓存，生产环境用 Redis。
type Idempotency struct {
	mu       sync.Mutex
	usedKeys map[string]bool
}

// NewIdempotency 创建幂等中间件
func NewIdempotency() *Idempotency {
	return &Idempotency{usedKeys: map[string]bool{}}
}

// Handle 幂等处理。仅对写操作（POST/PUT/DELETE）生效。
func (i *Idempotency) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != "POST" && c.Request.Method != "PUT" && c.Request.Method != "DELETE" {
			c.Next()
			return
		}
		key := c.GetHeader(IdempotencyHeader)
		if key == "" {
			apierrors.New("INVALID_IDEMPOTENCY_KEY", "缺少幂等键",
				"写操作必须携带 Idempotency-Key 头（硬规则#45）",
				"生成唯一幂等键后重试").Abort(c)
			return
		}
		i.mu.Lock()
		if i.usedKeys[key] {
			i.mu.Unlock()
			apierrors.New("DUPLICATE_REQUEST", "重复请求",
				"该幂等键已被使用", "请勿重复提交").Abort(c)
			return
		}
		i.usedKeys[key] = true
		i.mu.Unlock()
		c.Next()
	}
}
