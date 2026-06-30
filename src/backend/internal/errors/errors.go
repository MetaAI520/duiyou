// Package errors 提供结构化错误响应（硬规则#53）。
// 所有 API 错误返回 code+message+detail+recovery_hint+request_id 五字段结构。
package errors

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// APIError 结构化错误响应（硬规则#53）
type APIError struct {
	Code         string `json:"code"`          // 错误码（大写蛇形，如 MATCH_POOL_EMPTY）
	Message      string `json:"message"`        // 简短描述
	Detail       string `json:"detail"`        // 详细说明
	RecoveryHint string `json:"recovery_hint"` // 用户可执行的恢复建议
	RequestID    string `json:"request_id"`    // 请求追踪ID
}

// Error 实现error接口
func (e *APIError) Error() string {
	return fmt.Sprintf("[%s] %s", e.Code, e.Message)
}

// New 创建结构化错误
func New(code, message, detail, recovery string) *APIError {
	return &APIError{Code: code, Message: message, Detail: detail, RecoveryHint: recovery}
}

// Abort 中止请求并返回结构化错误。request_id 从 gin.Context 读取。
func (e *APIError) Abort(c *gin.Context) {
	e.RequestID = c.GetString("request_id")
	c.AbortWithStatusJSON(httpStatus(e.Code), e)
}

// httpStatus 根据错误码返回 HTTP 状态码
func httpStatus(code string) int {
	switch code {
	case "VALIDATION_ERROR", "INVALID_INPUT", "INVALID_IDEMPOTENCY_KEY":
		return http.StatusBadRequest
	case "UNAUTHORIZED", "TOKEN_EXPIRED":
		return http.StatusUnauthorized
	case "FORBIDDEN", "PERMISSION_DENIED":
		return http.StatusForbidden
	case "NOT_FOUND":
		return http.StatusNotFound
	case "RATE_LIMITED", "TOKEN_LIMIT_EXCEEDED":
		return http.StatusTooManyRequests
	case "CONFLICT", "DUPLICATE_REQUEST":
		return http.StatusConflict
	case "SAFETY_MELTDOWN":
		return http.StatusUnavailableForLegalReasons
	default:
		return http.StatusInternalServerError
	}
}
