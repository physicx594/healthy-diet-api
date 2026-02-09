package main

import (
	"fmt"
	"net/http"
)

// ==============================================
// 練習 3：JSON API
// 目標：學會處理 JSON request/response，做出前端能打的 API
// 執行方式：go run ex03-json-api/main.go
// ==============================================

// TODO 1: 定義 Todo struct，加上 json tag
// type Todo struct {
//     ID        int    `json:"id"`
//     Title     string `json:"title"`
//     Completed bool   `json:"completed"`
// }

// 用記憶體存放資料（還不用資料庫）
// var (
//     todos  = []Todo{}
//     nextID = 1
// )

// TODO 2: 寫一個 JSON 回應的 helper function
// 設定 Content-Type 為 application/json
// 設定 status code
// 用 json.NewEncoder(w).Encode(data) 回傳 JSON
// func jsonResponse(w http.ResponseWriter, status int, data any)

// TODO 3: 寫 GET /api/todos → 回傳所有 todos（JSON 陣列）
// func listTodos(w http.ResponseWriter, r *http.Request)

// TODO 4: 寫 POST /api/todos → 新增一個 todo
// 從 request body 讀取 JSON（用 json.NewDecoder(r.Body).Decode(&todo)）
// 自動產生 ID
// 回傳新建的 todo，status 201
// func createTodo(w http.ResponseWriter, r *http.Request)

// TODO 5: 寫 PUT /api/todos/{id} → 更新指定 todo
// 從 URL 取得 id（用 r.PathValue("id")）
// 從 body 讀取更新資料
// 找到對應的 todo 並更新
// 找不到就回 404
// 提示：用 strconv.Atoi() 把 string 轉 int
// func updateTodo(w http.ResponseWriter, r *http.Request)

// TODO 6: 寫 DELETE /api/todos/{id} → 刪除指定 todo
// 找不到就回 404
// 成功就回 204 No Content
// func deleteTodo(w http.ResponseWriter, r *http.Request)

// BONUS: 加上 CORS middleware，讓前端（不同 port）能打通
// func corsMiddleware(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         w.Header().Set("Access-Control-Allow-Origin", "*")
//         w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
//         w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
//         if r.Method == "OPTIONS" {
//             w.WriteHeader(http.StatusOK)
//             return
//         }
//         next.ServeHTTP(w, r)
//     })
// }

func main() {
	mux := http.NewServeMux()

	// 註冊路由（完成 TODO 後取消註解）
	// mux.HandleFunc("GET /api/todos", listTodos)
	// mux.HandleFunc("POST /api/todos", createTodo)
	// mux.HandleFunc("PUT /api/todos/{id}", updateTodo)
	// mux.HandleFunc("DELETE /api/todos/{id}", deleteTodo)

	// 加上 CORS middleware（完成 BONUS 後取消註解）
	// handler := corsMiddleware(mux)

	fmt.Println("JSON API Server 啟動在 http://localhost:8080")
	// http.ListenAndServe(":8080", handler)
	http.ListenAndServe(":8080", mux)
}

// 測試指令：
//
// 列出所有 todos
// curl http://localhost:8080/api/todos
//
// 新增 todo
// curl -X POST http://localhost:8080/api/todos \
//   -H "Content-Type: application/json" \
//   -d '{"title": "學 Go", "completed": false}'
//
// 更新 todo
// curl -X PUT http://localhost:8080/api/todos/1 \
//   -H "Content-Type: application/json" \
//   -d '{"title": "學 Go", "completed": true}'
//
// 刪除 todo
// curl -X DELETE http://localhost:8080/api/todos/1
