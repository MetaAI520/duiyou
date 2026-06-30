package middleware

import (
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	apierrors "duiyou/backend/internal/errors"
)

// RateLimiter 多级限流（硬规则#51：用户级+Token级）。令牌桶算法。
type RateLimiter struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucket
	rate    int // 每秒补充令牌数
	burst   int // 桶最大容量
}

type tokenBucket struct {
	tokens   int
	lastFill time.Time
}

// NewRateLimiter 创建限流器。rate=每秒令牌补充数，burst=桶容量。
func NewRateLimiter(rate, burst int) *RateLimiter {
	return &RateLimiter{buckets: map[string]*tokenBucket{}, rate: rate, burst: burst}
}

// Limit 限流中间件。keyFn 决定限流维度（用户ID/IP），空则用ClientIP兜底。
func (rl *RateLimiter) Limit(keyFn func(*gin.Context) string) gin.HandlerFunc {
	return func(c *gin.Context) {
		key := keyFn(c)
		if key == "" {
			key = c.ClientIP()
		}
		if !rl.allow(key) {
			c.Header("Retry-After", "1")
			apierrors.New("RATE_LIMITED", "请求过于频繁", "已达限流阈值", "稍后再试").Abort(c)
			return
		}
		c.Next()
	}
}

// allow 判断是否放行（令牌桶：按时间补充令牌，消耗1个令牌）
func (rl *RateLimiter) allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	b, ok := rl.buckets[key]
	if !ok {
		b = &tokenBucket{tokens: rl.burst, lastFill: time.Now()}
		rl.buckets[key] = b
	}
	elapsed := time.Since(b.lastFill).Seconds()
	b.tokens += int(elapsed * float64(rl.rate))
	if b.tokens > rl.burst {
		b.tokens = rl.burst
	}
	b.lastFill = time.Now()
	if b.tokens <= 0 {
		return false
	}
	b.tokens--
	return true
}
