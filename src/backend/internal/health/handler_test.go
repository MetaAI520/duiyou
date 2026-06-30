package health

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"duiyou/backend/internal/featureflags"
)

func newTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	// 使用独立 flags 实例，避免测试间污染
	flags := &featureflags.Flags{}
	h := New(flags)
	r.GET("/api/v1/health", h.Health)
	return r
}

func TestHealth_ReturnsOK(t *testing.T) {
	r := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
	var resp map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp["status"] != "ok" {
		t.Errorf("expected status=ok, got %v", resp["status"])
	}
	if resp["version"] == nil {
		t.Error("version missing")
	}
}

func TestHealth_FlagsDefaultOff(t *testing.T) {
	// 硬规则#10：新功能默认不可用，Feature Flag 默认关闭
	r := newTestRouter()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp struct {
		Flags map[string]bool `json:"flags"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	for name, on := range resp.Flags {
		if on {
			t.Errorf("flag %s should default to off", name)
		}
	}
}

func TestHealth_FlagsReflectState(t *testing.T) {
	gin.SetMode(gin.TestMode)
	flags := &featureflags.Flags{}
	flags.Set("user_system", true)
	h := New(flags)
	r := gin.New()
	r.GET("/api/v1/health", h.Health)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	var resp struct {
		Flags map[string]bool `json:"flags"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if !resp.Flags["user_system"] {
		t.Error("user_system should be on")
	}
}
