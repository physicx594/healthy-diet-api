# Phase 6：訂單

## 這個階段在做什麼？

實作完整的結帳流程：
1. 使用者填寫收件資訊 → 建立訂單
2. 訂單從購物車快照而來
3. 確認付款
4. 後台管理訂單

---

## 重要觀念

### 1. 快照 (Snapshot) — 為什麼不直接存商品 ID？

建立訂單時，我們不只存「買了哪些商品」，還要把**商品當時的完整資料**存下來。

為什麼？因為商品可能會：
- 被刪除
- 改價格
- 改名稱

如果只存 ID，之後查訂單時商品已經不存在了怎麼辦？

所以我們做「快照」：把當下的商品完整資料存到訂單的 `products` JSONB 欄位裡。

### 2. Keyed Object — 訂單的特殊格式

前端期望 `order.products` 是一個 keyed object（而不是陣列）：

```json
// ✅ 正確：keyed object
{
  "products": {
    "product-uuid-1": { "product": {...}, "qty": 2, "total": 100 },
    "product-uuid-2": { "product": {...}, "qty": 1, "total": 50 }
  }
}

// ❌ 錯誤：陣列
{
  "products": [
    { "product": {...}, "qty": 2, "total": 100 },
    { "product": {...}, "qty": 1, "total": 50 }
  ]
}
```

Go 裡面用 `map[string]CartItemSnapshot` 來表示：

```go
productsMap := make(map[string]CartItemSnapshot)
productsMap[productID] = CartItemSnapshot{...}
data, _ := json.Marshal(productsMap)
```

### 3. 建立訂單的完整流程

```
1. 驗證購物車不是空的
2. 取得 session（含優惠券資訊）
3. 取得購物車品項 + 商品資料
4. 快照 → 建立 products JSONB
5. 計算 total 和 final_total
6. 寫入 orders 表
7. 清空購物車
8. 清除 session 優惠券
9. 回傳 orderId
```

### 4. `create_at` — 訂單建立時間

用 Unix 秒儲存：

```go
CreateAt: time.Now().Unix()  // 例如 1707523200
```

前端會用 `new Date(create_at * 1000)` 轉換成可讀的日期。

### 5. 付款流程

這是簡化版的付款流程（沒有真的接金流）：

```
POST /api/pay/:id  →  把 is_paid 設為 true
```

實際專案中，你會接 Stripe、綠界等金流服務，付款成功後才更新狀態。

---

## API 端點

| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/order` | No | 建立訂單 |
| GET | `/api/order/:id` | No | 查詢訂單 |
| POST | `/api/pay/:id` | No | 確認付款 |
| GET | `/api/admin/orders` | Yes | 訂單列表（分頁） |
| PUT | `/api/admin/order/:id` | Yes | 更新訂單狀態 |

### 建立訂單

```bash
curl -X POST http://localhost:8080/api/order \
  -H "Content-Type: application/json" \
  --cookie "session_id=your-session-id" \
  -d '{
    "data": {
      "user": {
        "name": "王小明",
        "email": "test@example.com",
        "tel": "0912345678",
        "address": "台北市信義區"
      },
      "message": "請盡快出貨"
    }
  }'
```

回應：
```json
{
  "success": true,
  "orderId": "order-uuid"
}
```

---

## 常見問題

**Q: 訂單建立後購物車就清空了，使用者想再買怎麼辦？**
A: 重新加入購物車即可。這是正常的電商流程。

**Q: 為什麼 `create_at` 不用 `created_at`？**
A: 因為前端的 API 就叫 `create_at`（少了一個 d）。為了相容前端，我們照用。

**Q: 如果建立訂單失敗，購物車會被清空嗎？**
A: 不會。程式碼中是先建立訂單成功後，才清空購物車。如果建立訂單失敗，會直接回傳錯誤，不會執行清空操作。
