# Phase 1：專案骨架 + 資料庫 Schema

## 這個階段在做什麼？

建立一個 Go 後端專案的「地基」。就像蓋房子要先打地基一樣，我們先把專案結構、資料庫表格、程式碼生成工具都準備好。

---

## 重要觀念

### 1. Go Module — 管理專案依賴

```bash
go mod init healthy-diet-api
```

這行指令會建立 `go.mod` 檔案，它就像 Node.js 的 `package.json`，用來記錄你的專案名稱和用了哪些套件。

### 2. 專案結構 — 為什麼這樣分資料夾？

```
healthy-diet-api/
├── cmd/          → 程式進入點（可以有多個，例如 server、seed）
├── internal/     → 內部程式碼（外部套件無法引用）
│   ├── config/   → 環境變數設定
│   ├── db/       → 資料庫相關
│   ├── handler/  → HTTP 處理函式（接收請求、回傳回應）
│   ├── middleware/ → 中介層（認證、CORS、日誌等）
│   ├── service/  → 商業邏輯
│   └── router/   → 路由註冊
├── db/migrations/ → 資料庫遷移檔案
└── uploads/       → 上傳檔案存放處
```

**為什麼用 `internal/`？**
Go 語言有個特殊規則：放在 `internal/` 底下的程式碼，只有同專案的程式才能引用。這是一種保護機制，防止外部不小心用到你的內部實作。

### 3. Database Migration — 資料庫版本控制

Migration 就是「資料庫的 Git」。每次修改資料庫結構，都要寫一個 migration 檔案：

- `up.sql`：升級（建立表格、加欄位）
- `down.sql`：降級（刪除表格、移除欄位）

這樣的好處是：
- 團隊成員都能同步資料庫結構
- 可以在不同環境（開發、測試、正式）重現一樣的資料庫

```bash
make migrate-up    # 執行所有升級
make migrate-down  # 退回上一次的變更
```

### 4. sqlc — 從 SQL 自動產生 Go 程式碼

sqlc 是一個超棒的工具。你只需要：

1. 寫好 SQL 查詢（放在 `internal/db/query/` 裡）
2. 執行 `sqlc generate`
3. 它就會自動幫你產生**型別安全**的 Go 函式

例如你寫了：
```sql
-- name: GetProduct :one
SELECT * FROM products WHERE id = $1;
```

sqlc 會自動產生一個 `GetProduct(ctx, id)` 函式，回傳值的型別也都幫你定義好了。比起手動寫 `rows.Scan()`，省事又不容易出錯。

### 5. 資料庫設計重點

| 設計決策 | 原因 |
|---------|------|
| `image_url` 用 JSONB | 一個商品可能有多張圖片，用 JSON 陣列最方便 |
| `options` 用 JSONB | 商品選項是彈性欄位，不同商品可能有不同選項 |
| `is_enabled` 用 INT | 前端期望收到 `1` 或 `0`，不是 `true/false` |
| `create_at` 用 BIGINT | 存 Unix 時間戳（秒），方便前端處理 |
| `orders.products` 用 JSONB | 訂單快照商品資料，即使商品被刪也不影響歷史訂單 |
| `cart_items` 有 UNIQUE 約束 | 同一個 session + 同一個商品只能有一筆，重複加入就累加數量 |

### 6. .env — 環境變數

**永遠不要把密碼寫死在程式碼裡！**

我們用 `.env` 檔案存放敏感資訊（資料庫密碼、JWT 密鑰等），然後在 `.gitignore` 裡忽略它，這樣它就不會被推到 Git 上。

`.env.example` 則是範本，讓其他開發者知道需要設定哪些環境變數。

---

## 驗證方式

執行以下指令，確認一切正常：

```bash
# 1. 先啟動 PostgreSQL（用 Docker）
docker run -d --name healthy-diet-pg \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=healthy_diet \
  -p 5432:5432 postgres:16

# 2. 執行 migration
make migrate-up

# 3. 產生 sqlc 程式碼
make sqlc

# 4. 編譯整個專案
go build ./...
```

如果都沒有錯誤，Phase 1 就完成了！

---

## 常見問題

**Q: 為什麼不用 GORM 之類的 ORM？**
A: sqlc 讓你直接寫 SQL，效能更好、更透明。ORM 隱藏了太多細節，新手反而容易踩坑。而且 sqlc 產生的程式碼是型別安全的，跟 ORM 一樣方便。

**Q: 為什麼 migration 編號是 000001？**
A: 這是約定俗成的命名方式，用數字排序可以確保 migration 按正確順序執行。

**Q: JSONB 和 JSON 有什麼差別？**
A: JSONB 是 PostgreSQL 的二進制 JSON 格式，查詢效能比 JSON 好，也支援索引。一般來說都用 JSONB。
