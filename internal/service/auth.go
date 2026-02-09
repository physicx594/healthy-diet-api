package service

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	jwtSecret []byte
}

func NewAuthService(secret string) *AuthService {
	return &AuthService{jwtSecret: []byte(secret)}
}

// HashPassword 用 bcrypt 將密碼雜湊
func (s *AuthService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 比對密碼是否正確
func (s *AuthService) CheckPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateToken 產生 JWT token，回傳 token 字串和過期時間（Unix 秒）
func (s *AuthService) GenerateToken(uid string) (string, int64, error) {
	expiredAt := time.Now().Add(24 * time.Hour).Unix()

	claims := jwt.MapClaims{
		"uid": uid,
		"exp": expiredAt,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenStr, err := token.SignedString(s.jwtSecret)
	if err != nil {
		return "", 0, err
	}

	return tokenStr, expiredAt, nil
}

// ValidateToken 驗證 JWT token，回傳 uid
func (s *AuthService) ValidateToken(tokenStr string) (string, error) {
	token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		return s.jwtSecret, nil
	})
	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return "", jwt.ErrSignatureInvalid
	}

	uid, ok := claims["uid"].(string)
	if !ok {
		return "", jwt.ErrSignatureInvalid
	}

	return uid, nil
}
