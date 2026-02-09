package middleware

import (
	"net/http"
	"time"

	"healthy-diet-api/internal/db/sqlc"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SessionMiddleware 處理匿名購物車的 session cookie
// 首次請求會自動建立 session，cookie 有效期 30 天
func SessionMiddleware(pool *pgxpool.Pool) gin.HandlerFunc {
	queries := sqlc.New(pool)

	return func(c *gin.Context) {
		sessionID, err := c.Cookie("session_id")

		if err != nil || sessionID == "" {
			// 沒有 cookie，建立新 session
			session, err := queries.CreateSession(c.Request.Context())
			if err != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
					"success": false,
					"message": "建立 session 失敗",
				})
				return
			}
			sessionID = uuidToString(session.ID)

			c.SetSameSite(http.SameSiteNoneMode)
			c.SetCookie("session_id", sessionID, 30*24*int(time.Hour.Seconds()), "/", "", true, true)
		} else {
			// 有 cookie，驗證 session 是否存在
			parsed, parseErr := uuid.Parse(sessionID)
			if parseErr != nil {
				// cookie 無效，建立新的
				session, err := queries.CreateSession(c.Request.Context())
				if err != nil {
					c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
						"success": false,
						"message": "建立 session 失敗",
					})
					return
				}
				sessionID = uuidToString(session.ID)
				c.SetSameSite(http.SameSiteNoneMode)
				c.SetCookie("session_id", sessionID, 30*24*int(time.Hour.Seconds()), "/", "", true, true)
			} else {
				pgUUID := pgtype.UUID{Bytes: parsed, Valid: true}
				_, err := queries.GetSession(c.Request.Context(), pgUUID)
				if err != nil {
					// session 不存在，建立新的
					session, err := queries.CreateSession(c.Request.Context())
					if err != nil {
						c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
							"success": false,
							"message": "建立 session 失敗",
						})
						return
					}
					sessionID = uuidToString(session.ID)
					c.SetSameSite(http.SameSiteNoneMode)
					c.SetCookie("session_id", sessionID, 30*24*int(time.Hour.Seconds()), "/", "", true, true)
				}
			}
		}

		// 把 session_id 存到 context
		c.Set("session_id", sessionID)
		c.Next()
	}
}

// uuidToString 將 pgtype.UUID 轉成字串
func uuidToString(u pgtype.UUID) string {
	return uuid.UUID(u.Bytes).String()
}
