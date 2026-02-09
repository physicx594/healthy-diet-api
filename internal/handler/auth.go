package handler

import (
	"net/http"

	"healthy-diet-api/internal/db/sqlc"
	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthHandler struct {
	queries     *sqlc.Queries
	authService *service.AuthService
}

func NewAuthHandler(pool *pgxpool.Pool, authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		queries:     sqlc.New(pool),
		authService: authService,
	}
}

type signInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// SignIn 管理員登入
func (h *AuthHandler) SignIn(c *gin.Context) {
	var req signInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請提供帳號和密碼")
		return
	}

	// 用 email 找管理員
	admin, err := h.queries.GetAdminByEmail(c.Request.Context(), req.Username)
	if err != nil {
		errorResponse(c, http.StatusUnauthorized, "帳號或密碼錯誤")
		return
	}

	// 比對密碼
	if !h.authService.CheckPassword(admin.PasswordHash, req.Password) {
		errorResponse(c, http.StatusUnauthorized, "帳號或密碼錯誤")
		return
	}

	// 產生 JWT token
	uid := uuid.UUID(admin.ID.Bytes).String()
	token, expired, err := h.authService.GenerateToken(uid)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "產生 token 失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"token":   token,
		"expired": expired,
	})
}

// CheckUser 驗證 token 有效性
func (h *AuthHandler) CheckUser(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"success": true,
	})
}
