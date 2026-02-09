# Go 練習：從零到 REST API + PostgreSQL

## 學習路線

按照順序完成以下練習，每個練習都建立在前一個的基礎上：

| 練習 | 主題 | 學到什麼 |
|------|------|----------|
| ex01 | Go 基礎語法 | 變數、函式、struct、slice、map、error |
| ex02 | HTTP Server | 路由、handler、query/path 參數 |
| ex03 | JSON API | JSON 序列化、CRUD、CORS、middleware |
| ex04 | PostgreSQL | 資料庫連線、SQL 操作、Scan |
| ex05 | 完整整合 | REST API + DB + middleware + 錯誤處理 |

## 使用方式

1. 打開 `exXX/main.go`，閱讀 TODO 指示
2. 自己寫出程式碼
3. 卡住時參考 `exXX/solution.go.txt`

## 執行方式

```bash
# 基礎語法
go run ex01-basics/main.go

# HTTP Server（會持續執行，用 Ctrl+C 停止）
go run ex02-http-server/main.go

# JSON API
go run ex03-json-api/main.go

# PostgreSQL（需要先建立 DB）
createdb go_exercise
go get github.com/lib/pq
go run ex04-postgresql/main.go

# 完整 API
go run ex05-full-api/main.go
```

## PostgreSQL 設定

```bash
# 安裝（如果還沒有）
brew install postgresql@17
brew services start postgresql@17

# 建立資料庫
createdb go_exercise
```
