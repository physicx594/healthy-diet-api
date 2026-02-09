# Phase 3：商品 CRUD

## 這個階段在做什麼？

實作商品的完整「增刪改查」（CRUD）功能，包含：
- 前台：瀏覽商品（分頁 + 分類篩選）
- 後台：管理商品（新增、修改、刪除）

---

## 重要觀念

### 1. CRUD — 最基本的資料操作

CRUD 是四種基本操作的縮寫：
- **C**reate（新增）→ `POST /api/admin/product`
- **R**ead（查詢）→ `GET /api/products`、`GET /api/product/:id`
- **U**pdate（更新）→ `PUT /api/admin/product/:id`
- **D**elete（刪除）→ `DELETE /api/admin/product/:id`

幾乎所有的後端 API 都是在做這四件事。

### 2. 分頁 (Pagination) — 為什麼不一次全部載入？

想像一下你的商店有 10,000 件商品，如果一次全部回傳：
- 傳輸量巨大，使用者等很久
- 前端要渲染 10,000 個元素，瀏覽器會卡死

所以我們用「分頁」，每次只回傳 10 筆：

```go
const PageSize = 10

// 第 1 頁：LIMIT 10 OFFSET 0  （第 1~10 筆）
// 第 2 頁：LIMIT 10 OFFSET 10 （第 11~20 筆）
// 第 3 頁：LIMIT 10 OFFSET 20 （第 21~30 筆）
```

分頁回應格式：
```json
{
  "pagination": {
    "total_pages": 5,
    "current_page": 2,
    "has_pre": true,      // 有上一頁嗎？
    "has_next": true,     // 有下一頁嗎？
    "category": "飲品"    // 篩選的分類（選填）
  }
}
```

### 3. JSON 欄位命名 — 前端的混亂現實

這個專案的前端混用了 camelCase 和 snake_case：

```json
{
  "imageUrl": [...],       // camelCase
  "is_enabled": 1,         // snake_case
  "origin_price": 100,     // snake_case
  "price": 80              // 單一單字不受影響
}
```

我們在 handler 裡用 `gin.H` 手動構建回應，確保欄位名稱符合前端的期望：

```go
func productResponse(p sqlc.Product) gin.H {
    return gin.H{
        "id":           uuid.UUID(p.ID.Bytes).String(),
        "imageUrl":     imageURL,     // camelCase！
        "is_enabled":   p.IsEnabled,  // snake_case！
        "origin_price": p.OriginPrice,
    }
}
```

### 4. Request Body 包裹在 `{ data: {...} }` 中

前端新增/更新商品時，資料不是直接放在最外層，而是包在 `data` 裡面：

```json
// 前端送的 request body
{
  "data": {
    "title": "有機蘋果",
    "price": 50,
    "imageUrl": ["https://..."]
  }
}
```

所以我們的 Go struct 要這樣定義：

```go
type productRequest struct {
    Data struct {
        Title    string      `json:"title"`
        Price    int32       `json:"price"`
        ImageURL interface{} `json:"imageUrl"`
    } `json:"data"`
}
```

### 5. JSONB 欄位的處理

`image_url` 和 `options` 在 PostgreSQL 中是 JSONB 類型。sqlc 產生的 Go 型別是 `[]byte`。

寫入時：用 `json.Marshal()` 把 Go 物件變成 `[]byte`
讀取時：用 `json.Unmarshal()` 把 `[]byte` 變回 Go 物件

```go
// 寫入
imageURLBytes, _ := json.Marshal(req.Data.ImageURL)  // interface{} → []byte

// 讀取
var imageURL interface{}
json.Unmarshal(p.ImageUrl, &imageURL)  // []byte → interface{}
```

### 6. pgtype.UUID — sqlc 的 UUID 型別

sqlc + pgx/v5 使用 `pgtype.UUID` 而不是 `google/uuid`。兩者之間需要轉換：

```go
// string → pgtype.UUID
parsed, _ := uuid.Parse("some-uuid-string")
pgID := pgtype.UUID{Bytes: parsed, Valid: true}

// pgtype.UUID → string
str := uuid.UUID(p.ID.Bytes).String()
```

---

## API 端點

| Method | Path | Auth | 說明 |
|--------|------|------|------|
| GET | `/api/products?page=1&category=飲品` | No | 前台商品列表（分頁） |
| GET | `/api/products/all` | No | 全部啟用商品 |
| GET | `/api/product/:id` | No | 單一商品詳情 |
| GET | `/api/admin/products?page=1` | Yes | 後台商品列表 |
| POST | `/api/admin/product` | Yes | 新增商品 |
| PUT | `/api/admin/product/:id` | Yes | 更新商品 |
| DELETE | `/api/admin/product/:id` | Yes | 刪除商品 |

---

## 常見問題

**Q: 前台和後台的商品列表有什麼差別？**
A: 前台只顯示 `is_enabled = 1` 的商品（上架中）；後台顯示全部商品（包含已下架的）。

**Q: 為什麼 `is_enabled` 用 INT 而不是 BOOL？**
A: 因為前端期望收到整數 `1` 或 `0`，不是布林值 `true/false`。

**Q: 為什麼用 `interface{}` 來接 `imageUrl` 和 `options`？**
A: 因為這兩個欄位的結構是彈性的（前端可能傳字串陣列、物件等不同格式），用 `interface{}` 可以接受任何 JSON 值。
