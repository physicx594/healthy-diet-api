package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBURL      string
	JWTSecret  string
	Port       string
	UploadDir  string
	CORSOrigin string
}

func Load() *Config {
	// 載入 .env 檔案（如果有的話）
	godotenv.Load()

	return &Config{
		DBURL:      getEnv("DB_URL", "postgres://postgres:postgres@localhost:5432/healthy_diet?sslmode=disable"),
		JWTSecret:  getEnv("JWT_SECRET", "default-secret"),
		Port:       getEnv("PORT", "8080"),
		UploadDir:  getEnv("UPLOAD_DIR", "./uploads"),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
