package errors

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNew_FieldsSet(t *testing.T) {
	e := New("MATCH_POOL_EMPTY", "匹配池为空", "附近暂无新用户", "扩大搜索范围")
	if e.Code != "MATCH_POOL_EMPTY" || e.Message != "匹配池为空" {
		t.Error("fields not set correctly")
	}
}

func TestAPIError_ErrorString(t *testing.T) {
	e := New("NOT_FOUND", "用户不存在", "", "")
	if e.Error() != "[NOT_FOUND] 用户不存在" {
		t.Errorf("unexpected error string: %s", e.Error())
	}
}

func TestAbort_SetsRequestIDAndJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/test", func(c *gin.Context) {
		c.Set("request_id", "req_abc123")
		New("VALIDATION_ERROR", "参数错误", "昵称为空", "请填写昵称").Abort(c)
	})

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
	var resp APIError
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	if resp.RequestID != "req_abc123" {
		t.Errorf("request_id=%s, want req_abc123", resp.RequestID)
	}
	if resp.RecoveryHint != "请填写昵称" {
		t.Errorf("recovery_hint=%s", resp.RecoveryHint)
	}
}

func TestHTTPStatus_Mapping(t *testing.T) {
	cases := map[string]int{
		"VALIDATION_ERROR":     http.StatusBadRequest,
		"UNAUTHORIZED":         http.StatusUnauthorized,
		"FORBIDDEN":            http.StatusForbidden,
		"NOT_FOUND":            http.StatusNotFound,
		"RATE_LIMITED":         http.StatusTooManyRequests,
		"CONFLICT":             http.StatusConflict,
		"SAFETY_MELTDOWN":      http.StatusUnavailableForLegalReasons,
		"UNKNOWN_ERROR":        http.StatusInternalServerError,
		"TOKEN_LIMIT_EXCEEDED": http.StatusTooManyRequests,
	}
	for code, want := range cases {
		if got := httpStatus(code); got != want {
			t.Errorf("httpStatus(%s)=%d, want %d", code, got, want)
		}
	}
}
