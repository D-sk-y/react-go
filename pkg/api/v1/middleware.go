package v1

import (
	"net/http"

	"react-go/pkg/auth"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 校验 Authorization: Bearer <access_token>
// 通过后将 uid / username 写入 gin.Context 供后续 handler 使用
func AuthMiddleware(a *auth.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractBearer(c.GetHeader("Authorization"))
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "缺少访问令牌"})
			return
		}
		claims, err := a.ParseAccessToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": "访问令牌无效或已过期"})
			return
		}
		c.Set("uid", claims.UserID)
		c.Set("username", claims.Username)
		c.Next()
	}
}
