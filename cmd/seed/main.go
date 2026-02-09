package main

import (
	"context"
	"log"

	"healthy-diet-api/internal/config"
	"healthy-diet-api/internal/db/sqlc"
	"healthy-diet-api/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatalf("無法連線資料庫: %v", err)
	}
	defer pool.Close()

	queries := sqlc.New(pool)
	authService := service.NewAuthService(cfg.JWTSecret)

	// 預設管理員帳號
	email := "admin@example.com"
	password := "admin123"

	hash, err := authService.HashPassword(password)
	if err != nil {
		log.Fatalf("密碼雜湊失敗: %v", err)
	}

	admin, err := queries.CreateAdmin(context.Background(), sqlc.CreateAdminParams{
		Email:        email,
		PasswordHash: hash,
	})
	if err != nil {
		log.Fatalf("建立管理員失敗（可能已存在）: %v", err)
	}

	log.Printf("管理員建立成功！")
	log.Printf("  ID:    %s", admin.ID)
	log.Printf("  Email: %s", admin.Email)
	log.Printf("  密碼:  %s", password)
}
