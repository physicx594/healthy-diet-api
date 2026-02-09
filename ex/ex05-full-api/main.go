package main

import (
	"fmt"
)

// ==============================================
// 練習 5：完整 REST API + PostgreSQL
// 目標：整合前面所有練習，建立一個完整的 Todo API
//
// 功能需求：
//   GET    /api/todos      → 列出所有 todos
//   POST   /api/todos      → 新增 todo
//   GET    /api/todos/{id} → 取得單一 todo
//   PUT    /api/todos/{id} → 更新 todo
//   DELETE /api/todos/{id} → 刪除 todo
//
// 技術需求：
//   - JSON request/response
//   - PostgreSQL 存取
//   - CORS middleware（讓前端能打通）
//   - 統一的錯誤回應格式
//   - 請求 logging middleware
//
// 前置作業：
//   1. createdb go_exercise（如果還沒建的話）
//   2. go get github.com/lib/pq
//
// 執行方式：go run ex05-full-api/main.go
// ==============================================

// ---- 設定 ----

// const connStr = "host=localhost port=5432 user=postgres password= dbname=go_exercise sslmode=disable"

// ---- Model ----

// TODO 1: 定義 Todo struct（含 json tag）
// 加上 CreatedAt 欄位（time.Time 型別，json tag 為 "created_at"）

// TODO 2: 定義統一的錯誤回應 struct
// type ErrorResponse struct {
//     Error   string `json:"error"`
//     Message string `json:"message"`
// }

// ---- Database ----

// TODO 3: 寫 initDB，建立含 created_at 欄位的 table
// CREATE TABLE IF NOT EXISTS todos (
//     id SERIAL PRIMARY KEY,
//     title TEXT NOT NULL,
//     completed BOOLEAN DEFAULT FALSE,
//     created_at TIMESTAMP DEFAULT NOW()
// )

// ---- Helpers ----

// TODO 4: 寫 jsonResponse helper（同 ex03）

// TODO 5: 寫 errorResponse helper
// func errorResponse(w http.ResponseWriter, status int, message string) {
//     jsonResponse(w, status, ErrorResponse{
//         Error:   http.StatusText(status),
//         Message: message,
//     })
// }

// ---- Middleware ----

// TODO 6: 寫 loggingMiddleware，印出每個 request 的方法和路徑
// 提示：在 next.ServeHTTP 前後印出 log，可加上花費時間
// func loggingMiddleware(next http.Handler) http.Handler

// TODO 7: 寫 corsMiddleware（同 ex03）

// ---- Handlers ----

// 注意：handler 需要存取 db，有兩個做法：
// 方式 A：用全域變數（簡單但不推薦）
// 方式 B：用 closure（推薦）
//
// 方式 B 範例：
// func listTodosHandler(db *sql.DB) http.HandlerFunc {
//     return func(w http.ResponseWriter, r *http.Request) {
//         // 這裡可以用 db
//     }
// }

// TODO 8: 實作所有 handler（用 closure 方式）
// - listTodosHandler(db)   → GET /api/todos
// - createTodoHandler(db)  → POST /api/todos
// - getTodoHandler(db)     → GET /api/todos/{id}
// - updateTodoHandler(db)  → PUT /api/todos/{id}
// - deleteTodoHandler(db)  → DELETE /api/todos/{id}

// ---- Main ----

func main() {
	// TODO 9: 完成 main 函式
	// 1. 連線資料庫
	// 2. initDB
	// 3. 建立 mux，註冊所有路由
	// 4. 套用 middleware（logging → cors → mux）
	// 5. 啟動 server

	fmt.Println("完成所有 TODO 後，啟動你的完整 API！")
}

// 測試指令：
//
// 新增
// curl -X POST http://localhost:8080/api/todos \
//   -H "Content-Type: application/json" \
//   -d '{"title": "買牛奶"}'
//
// 列出全部
// curl http://localhost:8080/api/todos
//
// 取得單一
// curl http://localhost:8080/api/todos/1
//
// 更新
// curl -X PUT http://localhost:8080/api/todos/1 \
//   -H "Content-Type: application/json" \
//   -d '{"title": "買牛奶（已完成）", "completed": true}'
//
// 刪除
// curl -X DELETE http://localhost:8080/api/todos/1
//
// 測試錯誤處理
// curl http://localhost:8080/api/todos/999
// curl -X POST http://localhost:8080/api/todos \
//   -H "Content-Type: application/json" \
//   -d '{"invalid json'
