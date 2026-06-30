package middleware

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"

	apierrors "duiyou/backend/internal/errors"
)

// Claims JWT 自定义声明
type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

// ContextKeyUserID context 中 user_id 的键
const ContextKeyUserID = "user_id"

// JWTAuth JWT认证中间件。解析 Authorization: Bearer <token>，注入 user_id。
func JWTAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		auth := c.GetHeader("Authorization")
		if auth == "" {
			apierrors.New("UNAUTHORIZED", "未登录", "缺少Authorization头", "请先登录").Abort(c)
			return
		}
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			apierrors.New("UNAUTHORIZED", "认证格式错误", "需 Bearer <token>", "请使用正确格式").Abort(c)
			return
		}
		claims := &Claims{}
		token, err := jwt.ParseWithClaims(parts[1], claims, func(t *jwt.Token) (interface{}, error) {
			return []byte(secret), nil
		})
		if err != nil || !token.Valid {
			apierrors.New("TOKEN_EXPIRED", "登录已过期", "token无效或过期", "请重新登录").Abort(c)
			return
		}
		c.Set(ContextKeyUserID, claims.UserID)
		c.Next()
	}
}

// GenerateToken 生成JWT（供用户系统调用）
func GenerateToken(secret, userID string, expire time.Duration) (string, error) {
	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expire)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}
