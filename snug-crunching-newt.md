# Go 後端實作計畫 — 健康飲食 API

## 技術選型
- **框架**: Gin
- **資料庫**: PostgreSQL
- **DB 操作**: sqlc（寫 SQL → 自動產生型別安全 Go 程式碼）
- **認證**: golang-jwt/jwt (HS256)
- **Migration**: golang-migrate
- **專案位置**: `~/Desktop/healthy-diet-api/`

## 專案結構

```
healthy-diet-api/
├── cmd/
│   ├── server/main.go            # 進入點
│   └── seed/main.go              # 種子資料（建立初始管理員帳號）
├── internal/
│   ├── config/config.go          # 環境變數設定
│   ├── db/
│   │   ├── sqlc/                 # (自動產生) Go struct + query 方法
│   │   └── query/                # sqlc SQL 查詢定義
│   │       ├── products.sql
│   │       ├── carts.sql
│   │       ├── orders.sql
│   │       ├── coupons.sql
│   │       ├── uploads.sql
│   │       ├── users.sql
│   │       └── sessions.sql
│   ├── handler/                  # HTTP handlers（按 domain 分檔）
│   │   ├── auth.go
│   │   ├── product.go
│   │   ├── cart.go
│   │   ├── coupon.go
│   │   ├── order.go
│   │   ├── upload.go
│   │   └── response.go          # 共用回應 helper
│   ├── middleware/
│   │   ├── auth.go               # JWT 驗證
│   │   ├── cors.go               # CORS
│   │   ├── session.go            # 匿名購物車 session cookie
│   │   └── logger.go
│   ├── service/
│   │   ├── auth.go               # JWT 簽發/驗證、bcrypt
│   │   ├── cart.go               # 購物車金額計算、折扣邏輯
│   │   ├── order.go              # 建單邏輯（快照購物車 → 訂單）
│   │   └── pagination.go        # 分頁計算
│   └── router/router.go         # Gin 路由註冊
├── db/migrations/
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
├── uploads/                      # 本地圖片儲存
├── sqlc.yaml
├── Makefile
├── go.mod
├── .env / .env.example
└── .gitignore
```

## 依賴套件

```
github.com/gin-gonic/gin
github.com/jackc/pgx/v5
github.com/golang-jwt/jwt/v5
github.com/golang-migrate/migrate/v4
github.com/google/uuid
github.com/joho/godotenv
golang.org/x/crypto              # bcrypt
```

---

## 實作階段（每階段皆可獨立測試）

### Phase 1: 專案骨架 + 資料庫 Schema

**建立**:
- Go module 初始化、安裝依賴
- PostgreSQL migration（7 張表：admin_users, products, sessions, cart_items, coupons, orders, uploaded_images）
- sqlc.yaml 設定 + 產生 Go 程式碼
- Makefile（migrate-up/down, sqlc, run, seed）
- .env.example

**資料庫設計重點**:
- `products.image_url` → JSONB（字串陣列）
- `products.options` → JSONB（彈性欄位）
- `products.is_enabled` / `coupons.is_enabled` → INT（前端期望 `1|0` 整數）
- `orders.products` → JSONB（keyed object `{productId: CartItem}`，前端不是用陣列）
- `orders.create_at` / `coupons.due_date` → BIGINT（Unix 秒）
- `sessions` 表含 `coupon_code` + `coupon_percent`（購物車套用優惠券）
- `cart_items` 有 UNIQUE(session_id, product_id) 約束

**驗證**: `make migrate-up && make sqlc && go build ./...` 全部通過

---

### Phase 2: 認證（登入 + Token 驗證）

**端點**:
| Method | Path | 說明 |
|--------|------|------|
| POST | `/admin/signin` | 登入，回傳 `{ success, token, expired }` |
| POST | `/api/user/check` | 驗證 token 有效性 |

**關鍵細節**:
- 前端 `Authorization` header 放的是**原始 token**（沒有 "Bearer" 前綴）
- `expired` 欄位是 Unix 秒數
- 密碼用 bcrypt 雜湊
- `cmd/seed/main.go` 建立初始管理員帳號

**驗證**: curl 測試登入 + token 檢查

---

### Phase 3: 商品 CRUD

**端點**:
| Method | Path | Auth | 說明 |
|--------|------|------|------|
| GET | `/api/products?page=1` | No | 前台商品列表（分頁） |
| GET | `/api/products/all` | No | 全部商品 |
| GET | `/api/product/:id` | No | 單一商品詳情 |
| GET | `/api/admin/products?page=1` | Yes | 後台商品管理 |
| POST | `/api/admin/product` | Yes | 新增商品 |
| PUT | `/api/admin/product/:id` | Yes | 更新商品 |
| DELETE | `/api/admin/product/:id` | Yes | 刪除商品 |

**JSON 欄位名稱注意**（前端混用 camelCase 和 snake_case）:
- `imageUrl`（camelCase）
- `is_enabled`、`origin_price`（snake_case）
- 建立/更新 request body 包裹在 `{ data: {...} }` 中

**分頁回傳格式**: `{ total_pages, current_page, has_pre, has_next, category }`

**驗證**: 前端商品頁面能正常瀏覽 + 後台 CRUD 正常

---

### Phase 4: 購物車（Session-Based）

**端點**:
| Method | Path | 說明 |
|--------|------|------|
| GET | `/api/cart` | 取得購物車 |
| POST | `/api/cart` | 加入商品 |
| PUT | `/api/cart/:id` | 更新數量 |
| DELETE | `/api/cart/:id` | 刪除單一品項 |
| DELETE | `/api/carts` | 清空購物車 |

**Session 機制**:
- 用 HttpOnly cookie（`session_id`）識別匿名使用者
- 首次請求自動建立 session，cookie 有效期 30 天
- Session middleware 套用在所有 `/api/` 公開路由

**購物車回應格式**:
```json
{
  "success": true,
  "data": {
    "carts": [{
      "id": "cart-item-uuid",
      "product_id": "...",
      "product": { /* 完整商品物件 */ },
      "qty": 2,
      "total": 500,        // price × qty
      "final_total": 450,  // 套用優惠券後
      "coupon": { "code": "SAVE10", "percent": 90 }
    }],
    "total": 500,
    "final_total": 450
  }
}
```

**驗證**: 前端加入購物車 → 數量變更 → 刪除品項皆正常

---

### Phase 5: 優惠券

**端點**:
| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/coupon` | No | 套用優惠券 → 回傳 `{ data: { final_total } }` |
| GET | `/api/admin/coupons` | Yes | 優惠券列表（分頁） |
| POST | `/api/admin/coupon` | Yes | 新增 |
| PUT | `/api/admin/coupon/:id` | Yes | 更新 |
| DELETE | `/api/admin/coupon/:id` | Yes | 刪除 |

**折扣語意**: `percent` = 付款百分比。`percent: 80` = 打八折（八折 = 付 80%）。`final_total = total × percent ÷ 100`

**驗證**: 購物車頁面輸入優惠碼 → 折扣金額正確顯示

---

### Phase 6: 訂單

**端點**:
| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/order` | No | 建立訂單（從購物車） |
| GET | `/api/order/:id` | No | 查詢訂單 |
| POST | `/api/pay/:id` | No | 確認付款 |
| GET | `/api/admin/orders` | Yes | 訂單列表（分頁） |
| PUT | `/api/admin/order/:id` | Yes | 更新訂單狀態 |

**建立訂單邏輯**:
1. 快照當前購物車（含商品完整資料）→ 存入 `orders.products`（JSONB keyed object）
2. `create_at` = 當前 Unix 秒
3. 清空購物車 + session 優惠券
4. 回傳 `{ success, orderId }`

**關鍵**: `order.products` 是 `{ [productId]: CartItem }` keyed object，不是陣列

**驗證**: 完整結帳流程 → 付款確認 → 後台訂單管理

---

### Phase 7: 圖片上傳

**端點**:
| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/admin/upload` | Yes | 上傳圖片（multipart/form-data, field: `file`） |
| GET | `/api/admin/upload` | Yes | 圖片列表 |
| DELETE | `/api/admin/upload/:id` | Yes | 刪除圖片 |

- 檔案存在 `uploads/` 目錄，Gin 用 `r.Static("/uploads", "./uploads")` 提供靜態存取
- 限制 2MB、僅限圖片格式
- 回傳 `{ success, imageUrl: "http://localhost:8080/uploads/xxx.jpg" }`

---

### Phase 8: 前端修改（最小變動）

只需改動 **7 個檔案**:

1. **`.env`** → `VITE_API_URL=http://localhost:8080`
2. **`src/api/client.ts`** → 加 `withCredentials: true`（session cookie 跨域）
3. **`src/api/products.ts`** → 移除 `/${uuid}` 路徑段
4. **`src/api/cart.ts`** → 同上
5. **`src/api/orders.ts`** → 同上
6. **`src/api/coupons.ts`** → 同上
7. **`src/api/upload.ts`** → 同上

**不需要改動**: 所有 TypeScript 型別、Store 邏輯、元件邏輯

---

## 開發環境設定

```bash
# PostgreSQL (Docker)
docker run -d --name healthy-diet-pg \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=healthy_diet \
  -p 5432:5432 postgres:16

# 安裝工具
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

**.env.example**:
```env
DB_URL=postgres://postgres:postgres@localhost:5432/healthy_diet?sslmode=disable
JWT_SECRET=your-secret-key-change-in-production
PORT=8080
UPLOAD_DIR=./uploads
CORS_ORIGIN=http://localhost:5173
```

**開發循環**: 改 SQL → `make sqlc` → 改 Go → `make run` → 前端 `pnpm dev` 測試

---

## 驗證清單（End-to-End）

- [ ] 前台：商品列表分頁、商品詳情
- [ ] 前台：加入購物車、修改數量、刪除、清空
- [ ] 前台：套用優惠券折扣正確
- [ ] 前台：結帳填寫表單 → 建立訂單 → 付款確認
- [ ] 後台：管理員登入/登出
- [ ] 後台：商品 CRUD（含圖片上傳）
- [ ] 後台：優惠券 CRUD
- [ ] 後台：訂單列表、切換付款狀態
- [ ] 後台：圖片管理（上傳/列表/刪除）
