# Phase 4：購物車（Session-Based）

## 這個階段在做什麼？

實作匿名購物車功能。使用者不需要登入就能把商品加到購物車。我們用 cookie 裡的 session ID 來識別每位使用者。

---

## 重要觀念

### 1. Session 機制 — 怎麼識別匿名使用者？

因為是「匿名購物車」（不需要登入），我們需要一個方法來識別「你是誰」。

做法是：
1. 使用者第一次訪問 → 後端自動建立一個 session（UUID）
2. 把這個 UUID 放到 cookie（`session_id`）回傳給瀏覽器
3. 之後每次請求，瀏覽器會自動帶上這個 cookie
4. 後端用 cookie 裡的 session_id 來查找對應的購物車

```
第一次請求：
瀏覽器 → 後端：「我要看商品列表」（沒有 cookie）
後端 → 瀏覽器：「商品列表 + Set-Cookie: session_id=abc-123」

第二次請求：
瀏覽器 → 後端：「把蘋果加到購物車」（Cookie: session_id=abc-123）
後端：「好，我知道 abc-123 是你，幫你加蘋果」
```

### 2. HttpOnly Cookie — 安全的 Cookie

```go
c.SetCookie("session_id", sessionID,
    30*24*3600,  // 有效期 30 天（秒）
    "/",         // 路徑：所有路由都能讀到
    "",          // domain：空 = 當前 domain
    true,        // secure：只在 HTTPS 傳送
    true,        // httpOnly：JavaScript 無法讀取
)
```

`HttpOnly = true` 很重要！這表示前端的 JavaScript 無法用 `document.cookie` 讀取這個 cookie，可以防止 XSS 攻擊偷走 session。

### 3. UPSERT — 聰明的新增/更新

當同一商品被加入購物車兩次時，我們不想新增兩筆記錄，而是要累加數量。

SQL 的 `ON CONFLICT ... DO UPDATE` 可以做到：

```sql
INSERT INTO cart_items (session_id, product_id, qty)
VALUES ($1, $2, $3)
ON CONFLICT (session_id, product_id)      -- 如果已經存在
DO UPDATE SET qty = cart_items.qty + EXCLUDED.qty  -- 就累加數量
```

這叫做 "UPSERT"（INSERT + UPDATE 的合成詞）。

### 4. JOIN 查詢 — 一次取得購物車 + 商品資料

購物車品項只儲存 `product_id`，但前端需要完整的商品資料（名稱、價格等）。

用 JOIN 一次查出來：

```sql
SELECT ci.*, p.*
FROM cart_items ci
JOIN products p ON ci.product_id = p.id
WHERE ci.session_id = $1
```

這比「先查購物車，再一一查商品」效率高很多（1 次查詢 vs N+1 次查詢）。

### 5. 購物車金額計算

```
total       = Σ(price × qty)          -- 原價總計
final_total = total × percent ÷ 100   -- 折扣後總計
```

例如：
- 蘋果 $50 × 2 = $100
- 橘子 $30 × 1 = $30
- total = $130
- 優惠券 80 折（percent = 80）
- final_total = 130 × 80 / 100 = $104

---

## 購物車回應格式

```json
{
  "success": true,
  "data": {
    "carts": [
      {
        "id": "cart-item-uuid",
        "product_id": "product-uuid",
        "product": {
          "id": "product-uuid",
          "title": "有機蘋果",
          "price": 50,
          ...
        },
        "qty": 2,
        "total": 100,
        "final_total": 80,
        "coupon": { "code": "SAVE20", "percent": 80 }
      }
    ],
    "total": 100,
    "final_total": 80
  }
}
```

---

## API 端點

| Method | Path | 說明 |
|--------|------|------|
| GET | `/api/cart` | 取得購物車 |
| POST | `/api/cart` | 加入商品（body: `{data: {product_id, qty}}`） |
| PUT | `/api/cart/:id` | 更新數量（body: `{data: {qty}}`） |
| DELETE | `/api/cart/:id` | 刪除單一品項 |
| DELETE | `/api/carts` | 清空購物車 |

---

## 常見問題

**Q: 為什麼不用 localStorage 存購物車？**
A: localStorage 只在前端，換個瀏覽器就看不到了。存在後端（資料庫）的好處是：換裝置也能看到同一個購物車（只要 cookie 還在）。

**Q: Session 30 天到期後怎麼辦？**
A: Cookie 過期後，下次請求會自動建立新的 session。舊的購物車資料還在資料庫，但已經沒有人能存取了。

**Q: `withCredentials: true` 是什麼？**
A: 前端用 axios 發跨域請求時，預設不會帶 cookie。加上 `withCredentials: true` 才會帶 cookie，這樣後端才能讀到 `session_id`。
