package middleware

import (
	"net/http"

	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware 驗證 JWT token
// 注意：前端的 Authorization header 放的是「原始 token」，沒有 "Bearer " 前綴
func AuthMiddleware(authService *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := c.GetHeader("Authorization")
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "請先登入",
			})
			return
		}

		uid, err := authService.ValidateToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "token 無效或已過期",
			})
			return
		}

		// 把 uid 存到 context 中，後續 handler 可以使用
		c.Set("uid", uid)
		c.Next()
	}
}
