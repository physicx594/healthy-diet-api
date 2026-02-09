package main

import (
	"context"
	"log"

	"healthy-diet-api/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// 載入設定
	cfg := config.Load()

	// 連線資料庫
	pool, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatalf("無法連線資料庫: %v", err)
	}
	defer pool.Close()

	// 測試連線
	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("資料庫 ping 失敗: %v", err)
	}
	log.Println("資料庫連線成功!")

	log.Printf("伺服器將啟動在 port %s", cfg.Port)
}
