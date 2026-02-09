package main

import (
	"fmt"
	"net/http"
)

// ==============================================
// 練習 2：HTTP Server 基礎
// 目標：用標準庫建立 HTTP server，處理路由
// 執行方式：go run ex02-http-server/main.go
// 測試方式：用瀏覽器或 curl 打 http://localhost:8080
// ==============================================

// TODO 1: 寫一個 handler function，回應 "Hello, Go Server!"
// 路由：GET /
// func homeHandler(w http.ResponseWriter, r *http.Request)
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello, Go Server!")
}

// TODO 2: 寫一個 handler，從 URL query 讀取 name 參數
// 路由：GET /hello?name=David → 回應 "Hello, David!"
// 如果沒有 name 參數，回應 "Hello, World!"
// 提示：用 r.URL.Query().Get("name")
// func helloHandler(w http.ResponseWriter, r *http.Request)

// TODO 3: 寫一個 handler，只允許 GET 方法
// 路由：GET /health → 回應 "OK"
// 其他方法 → 回應 405 Method Not Allowed
// 提示：用 r.Method 判斷，用 http.Error() 回應錯誤
// func healthHandler(w http.ResponseWriter, r *http.Request)

// TODO 4: 寫一個 handler，從 URL path 讀取參數
// 路由：GET /users/{id} → 回應 "User ID: {id}"
// 提示：Go 1.22+ 支援 http.ServeMux 路由參數
//       用 r.PathValue("id") 取得參數
// func userHandler(w http.ResponseWriter, r *http.Request)

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// 處理 preflight request
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	mux := http.NewServeMux()

	// 註冊路由（完成 TODO 後取消註解）
	mux.HandleFunc("GET /", homeHandler)
	// mux.HandleFunc("GET /hello", helloHandler)
	// mux.HandleFunc("GET /health", healthHandler)
	// mux.HandleFunc("GET /users/{id}", userHandler)

	fmt.Println("Server 啟動在 http://localhost:7777")
	err := http.ListenAndServe(":7777", corsMiddleware(mux))
	fmt.Println("ListenAndServe error:", err)
}

// 測試指令（在另一個 terminal 執行）：
// curl http://localhost:8080/
// curl http://localhost:8080/hello?name=David
// curl http://localhost:8080/health
// curl -X POST http://localhost:8080/health   （應該得到 405）
// curl http://localhost:8080/users/42
