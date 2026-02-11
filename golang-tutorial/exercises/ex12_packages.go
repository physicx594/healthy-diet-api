// ============================================
// Ex12: Package 與 Module
// ============================================
// 這個檔案是概念說明，不需要執行
//
// 學習重點:
//   - Go Module 系統
//   - Package 命名與組織
//   - 可見性規則（大寫 = 公開）
//   - import 路徑
//   - 你的專案結構分析

package main

import "fmt"

func main() {
	fmt.Println("========================================")
	fmt.Println("Go Package 與 Module 概念教學")
	fmt.Println("========================================")

	fmt.Println(`
┌─────────────────────────────────────────────────────┐
│                 GO MODULE 基礎                       │
├─────────────────────────────────────────────────────┤
│                                                     │
│  # 建立新專案                                        │
│  mkdir my-project && cd my-project                  │
│  go mod init my-project                             │
│                                                     │
│  # go.mod 檔案（類似 package.json）                   │
│  module my-project                                  │
│  go 1.22                                            │
│  require (                                          │
│      github.com/gin-gonic/gin v1.9.1                │
│  )                                                  │
│                                                     │
│  # 安裝套件                                          │
│  go get github.com/gin-gonic/gin                    │
│                                                     │
│  # 整理依賴                                          │
│  go mod tidy                                        │
│                                                     │
└─────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────┐
│              可見性規則（超重要！）                     │
├─────────────────────────────────────────────────────┤
│                                                     │
│  大寫開頭 = 公開 (exported)                           │
│  小寫開頭 = 私有 (unexported)                         │
│                                                     │
│  type Product struct {    // ✅ 公開                 │
│      Title string         // ✅ 公開欄位             │
│      price int            // ❌ 私有欄位             │
│  }                                                  │
│                                                     │
│  func NewProduct() {}     // ✅ 公開函式             │
│  func helper() {}         // ❌ 私有函式             │
│                                                     │
│  var MaxRetries = 3       // ✅ 公開變數             │
│  var defaultTimeout = 5   // ❌ 私有變數             │
│                                                     │
└─────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────┐
│          你的專案 healthy-diet-api 結構               │
├─────────────────────────────────────────────────────┤
│                                                     │
│  healthy-diet-api/                                  │
│  ├── go.mod                # Module 定義            │
│  ├── go.sum                # 依賴校驗碼             │
│  ├── cmd/                                           │
│  │   ├── server/                                    │
│  │   │   └── main.go       # 程式進入點             │
│  │   └── seed/                                      │
│  │       └── main.go       # 種子資料腳本           │
│  ├── internal/             # 私有套件（外部不能引用）│
│  │   ├── config/                                    │
│  │   │   └── config.go     # 設定載入               │
│  │   ├── db/sqlc/          # 資料庫查詢（自動產生）  │
│  │   │   ├── db.go                                  │
│  │   │   ├── models.go     # 資料模型               │
│  │   │   ├── products.sql.go                        │
│  │   │   └── ...                                    │
│  │   ├── handler/          # HTTP 處理器            │
│  │   │   ├── product.go                             │
│  │   │   ├── auth.go                                │
│  │   │   ├── cart.go                                │
│  │   │   └── response.go   # 共用回應               │
│  │   ├── middleware/       # 中間件                  │
│  │   │   ├── auth.go                                │
│  │   │   ├── cors.go                                │
│  │   │   └── logger.go                              │
│  │   ├── router/           # 路由設定               │
│  │   │   └── router.go                              │
│  │   └── service/          # 業務邏輯               │
│  │       ├── auth.go                                │
│  │       ├── cart.go                                │
│  │       ├── order.go                               │
│  │       └── pagination.go                          │
│  ├── db/                   # SQL migration          │
│  ├── docs/                 # API 文件               │
│  └── uploads/              # 上傳檔案               │
│                                                     │
│  這就是典型的 Go 專案結構！                           │
│  - cmd/     → 可執行檔的進入點                       │
│  - internal/→ 私有程式碼（不能被外部 import）        │
│  - handler  → 處理 HTTP 請求                        │
│  - service  → 業務邏輯                              │
│  - db/sqlc  → 資料庫層                              │
│                                                     │
└─────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────┐
│                 Import 範例                          │
├─────────────────────────────────────────────────────┤
│                                                     │
│  import (                                           │
│      // 標準庫                                       │
│      "fmt"                                          │
│      "net/http"                                     │
│                                                     │
│      // 專案內部套件                                 │
│      "healthy-diet-api/internal/config"             │
│      "healthy-diet-api/internal/handler"            │
│                                                     │
│      // 第三方套件                                   │
│      "github.com/gin-gonic/gin"                     │
│      "github.com/jackc/pgx/v5/pgxpool"              │
│  )                                                  │
│                                                     │
│  慣例: 標準庫 → 空行 → 專案套件 → 空行 → 第三方      │
│                                                     │
└─────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────┐
│                 常用指令                             │
├─────────────────────────────────────────────────────┤
│                                                     │
│  go run cmd/server/main.go   # 執行程式             │
│  go build ./cmd/server       # 編譯                 │
│  go test ./...               # 跑全部測試           │
│  go mod tidy                 # 整理依賴             │
│  go mod download             # 下載依賴             │
│  go fmt ./...                # 格式化全部程式碼     │
│  go vet ./...                # 靜態分析             │
│                                                     │
└─────────────────────────────────────────────────────┘
`)
}
