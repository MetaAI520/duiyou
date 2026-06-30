package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestIdempotency_GetSkipsCheck(t *testing.T) {
	// GET 请求不校验幂等键
	gin.SetMode(gin.TestMode)
	i := NewIdempotency()
	r := gin.New()
	r.Use(i.Handle())
	r.GET("/", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Errorf("GET should skip idempotency check, got %d", w.Code)
	}
}

func TestIdempotency_PostMissingKey(t *testing.T) {
	gin.SetMode(gin.TestMode)
	i := NewIdempotency()
	r := gin.New()
	r.Use(i.Handle())
	r.POST("/", func(c *gin.Context) { c.Status(200) })

	req := httptest.NewRequest(http.MethodPost, "/", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("POST without key should be 400, got %d", w.Code)
	}
}

func TestIdempotency_DuplicateKeyReturns409(t *testing.T) {
	gin.SetMode(gin.TestMode)
	i := NewIdempotency()
	r := gin.New()
	r.Use(i.Handle())
	r.POST("/", func(c *gin.Context) { c.Status(201) })

	// 第一次请求成功
	req1 := httptest.NewRequest(http.MethodPost, "/", nil)
	req1.Header.Set(IdempotencyHeader, "key-001")
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != 201 {
		t.Fatalf("first request: expected 201, got %d", w1.Code)
	}

	// 相同key的第二次请求返回409
	req2 := httptest.NewRequest(http.MethodPost, "/", nil)
	req2.Header.Set(IdempotencyHeader, "key-001")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusConflict {
		t.Errorf("duplicate key: expected 409, got %d", w2.Code)
	}
}

func TestIdempotency_DifferentKeysBothSucceed(t *testing.T) {
	gin.SetMode(gin.TestMode)
	i := NewIdempotency()
	r := gin.New()
	r.Use(i.Handle())
	r.POST("/", func(c *gin.Context) { c.Status(201) })

	for _, key := range []string{"key-A", "key-B"} {
		req := httptest.NewRequest(http.MethodPost, "/", nil)
		req.Header.Set(IdempotencyHeader, key)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != 201 {
			t.Errorf("key %s: expected 201, got %d", key, w.Code)
		}
	}
}
