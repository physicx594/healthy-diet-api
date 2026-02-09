package main

import (
	"fmt"
)

// ==============================================
// 練習 4：PostgreSQL 連線
// 目標：學會用 Go 連接 PostgreSQL，執行基本 CRUD
// 前置作業：
//   1. 確保 PostgreSQL 已啟動
//   2. 建立資料庫：createdb go_exercise
//   3. 安裝套件：go get github.com/lib/pq
// 執行方式：go run ex04-postgresql/main.go
// ==============================================

// TODO 0: import 需要的套件
// import (
//     "database/sql"
//     "fmt"
//     "log"
//     _ "github.com/lib/pq"  // PostgreSQL driver（底線表示只要 init，不直接使用）
// )

// 連線字串（依你的環境修改）
// const connStr = "host=localhost port=5432 user=postgres password= dbname=go_exercise sslmode=disable"

// TODO 1: 定義 Todo struct
// type Todo struct {
//     ID        int
//     Title     string
//     Completed bool
// }

// TODO 2: 寫 initDB 函式，建立 todos table
// func initDB(db *sql.DB) error {
//     query := `
//     CREATE TABLE IF NOT EXISTS todos (
//         id SERIAL PRIMARY KEY,
//         title TEXT NOT NULL,
//         completed BOOLEAN DEFAULT FALSE
//     )`
//     _, err := db.Exec(query)
//     return err
// }

// TODO 3: 寫 insertTodo，新增一筆資料並回傳含有 ID 的 Todo
// 提示：用 db.QueryRow + RETURNING id 取得自動產生的 ID
// func insertTodo(db *sql.DB, title string) (Todo, error)

// TODO 4: 寫 getAllTodos，查詢所有 todos
// 提示：用 db.Query() 取得 *sql.Rows，再用 for rows.Next() 逐筆讀取
// 記得 defer rows.Close()
// func getAllTodos(db *sql.DB) ([]Todo, error)

// TODO 5: 寫 updateTodo，更新指定 ID 的 todo
// 提示：用 db.Exec()，檢查 result.RowsAffected() 判斷是否有更新
// func updateTodo(db *sql.DB, id int, title string, completed bool) error

// TODO 6: 寫 deleteTodo，刪除指定 ID 的 todo
// func deleteTodo(db *sql.DB, id int) error

func main() {
	// TODO: 取消以下註解

	// 連線資料庫
	// db, err := sql.Open("postgres", connStr)
	// if err != nil {
	//     log.Fatal("連線失敗:", err)
	// }
	// defer db.Close()

	// // 測試連線
	// if err := db.Ping(); err != nil {
	//     log.Fatal("Ping 失敗:", err)
	// }
	// fmt.Println("成功連線到 PostgreSQL!")

	// // 建立 table
	// if err := initDB(db); err != nil {
	//     log.Fatal("建立 table 失敗:", err)
	// }

	// // 新增
	// todo1, _ := insertTodo(db, "學 Go")
	// todo2, _ := insertTodo(db, "學 PostgreSQL")
	// fmt.Printf("新增: %+v\n", todo1)
	// fmt.Printf("新增: %+v\n", todo2)

	// // 查詢全部
	// todos, _ := getAllTodos(db)
	// fmt.Println("所有 Todos:")
	// for _, t := range todos {
	//     fmt.Printf("  %+v\n", t)
	// }

	// // 更新
	// updateTodo(db, todo1.ID, "學 Go（進行中）", false)

	// // 刪除
	// deleteTodo(db, todo2.ID)

	// // 再查一次
	// todos, _ = getAllTodos(db)
	// fmt.Println("更新後:")
	// for _, t := range todos {
	//     fmt.Printf("  %+v\n", t)
	// }

	fmt.Println("完成所有 TODO 後，取消上方註解來測試！")
}
