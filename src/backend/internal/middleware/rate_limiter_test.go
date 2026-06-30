package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRateLimiter_AllowsUnderLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(100, 5) // 高补充速率，不会触发
	r := gin.New()
	r.Use(rl.Limit(func(c *gin.Context) string { return "user1" }))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	for i := 0; i < 5; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Errorf("request %d: expected 200, got %d", i, w.Code)
		}
	}
}

func TestRateLimiter_BlocksOverLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(0, 2) // rate=0 不补充，burst=2
	r := gin.New()
	r.Use(rl.Limit(func(c *gin.Context) string { return "user1" }))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Errorf("request %d: expected 200, got %d", i, w.Code)
		}
	}
	// 第三次应被限流（429）
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", w.Code)
	}
	if w.Header().Get("Retry-After") == "" {
		t.Error("Retry-After header missing")
	}
}

func TestRateLimiter_PerKeyIsolation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rl := NewRateLimiter(0, 1) // 每用户限1次
	r := gin.New()
	keys := []string{"userA", "userB"}
	idx := 0
	r.Use(rl.Limit(func(c *gin.Context) string {
		k := keys[idx]
		idx++
		return k
	}))
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	// userA 用掉1次，userB 用掉1次，都应放行（key隔离）
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Errorf("request %d: expected 200, got %d", i, w.Code)
		}
	}
}
