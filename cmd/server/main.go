package main

import (
	"context"
	"log"

	"healthy-diet-api/internal/config"
	"healthy-diet-api/internal/router"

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

	// 設定路由
	r := router.Setup(pool, cfg)

	// 啟動伺服器
	log.Printf("伺服器啟動在 http://localhost:%s", cfg.Port)
	if err := r.Run(":" + cfg.Port); err != nil {
		log.Fatalf("伺服器啟動失敗: %v", err)
	}
}
