# Phase 5：優惠券

## 這個階段在做什麼？

實作優惠券功能：
- 前台：使用者在購物車頁面輸入優惠碼，套用折扣
- 後台：管理員管理優惠券（新增、修改、刪除、列表）

---

## 重要觀念

### 1. 折扣語意 — `percent` 代表什麼？

`percent` 是「付款百分比」，不是「折扣百分比」。

| percent | 意思 | 計算方式 |
|---------|------|---------|
| 80 | 八折（付 80%） | total × 80 ÷ 100 |
| 90 | 九折（付 90%） | total × 90 ÷ 100 |
| 50 | 五折（付 50%） | total × 50 ÷ 100 |

```go
func CalcFinalTotal(total int, percent int) int {
    if percent <= 0 || percent >= 100 {
        return total  // 無折扣
    }
    return int(math.Round(float64(total) * float64(percent) / 100))
}
```

### 2. 優惠券與 Session 的關聯

優惠券資訊存在 `sessions` 表裡（不是 `cart_items`）：

```
sessions 表：
  id | coupon_code | coupon_percent
  ---+-------------+---------------
  abc| SAVE20      | 80
```

為什麼？因為優惠券是「整筆購物車」的折扣，不是「單一商品」的折扣。

套用優惠券的流程：
1. 前端送 `{ data: { code: "SAVE20" } }`
2. 後端查詢優惠券是否存在、是否啟用、是否過期
3. 把 code 和 percent 存到 session
4. 回傳折扣後金額

### 3. 優惠券驗證流程

```go
// 1. 查詢優惠券
coupon, err := queries.GetCouponByCode(ctx, code)

// 2. 檢查是否啟用
if coupon.IsEnabled != 1 {
    return "此優惠券已停用"
}

// 3. 檢查是否過期（due_date 是 Unix 秒）
if coupon.DueDate > 0 && coupon.DueDate < time.Now().Unix() {
    return "此優惠券已過期"
}

// 4. 存到 session
queries.UpdateSessionCoupon(ctx, UpdateSessionCouponParams{
    ID:            sessionID,
    CouponCode:    coupon.Code,
    CouponPercent: coupon.Percent,
})
```

### 4. `due_date` 用 Unix 秒

`due_date` 存的是 Unix 時間戳（從 1970/1/1 到目標日期的秒數）。

```
2024-12-31 23:59:59 UTC → 1735689599
```

前端通常會用 `new Date(due_date * 1000)` 來轉換（JavaScript 的 Date 用毫秒，所以要 ×1000）。

---

## API 端點

| Method | Path | Auth | 說明 |
|--------|------|------|------|
| POST | `/api/coupon` | No | 套用優惠券 |
| GET | `/api/admin/coupons` | Yes | 優惠券列表（分頁） |
| POST | `/api/admin/coupon` | Yes | 新增優惠券 |
| PUT | `/api/admin/coupon/:id` | Yes | 更新優惠券 |
| DELETE | `/api/admin/coupon/:id` | Yes | 刪除優惠券 |

### 套用優惠券

```bash
curl -X POST http://localhost:8080/api/coupon \
  -H "Content-Type: application/json" \
  --cookie "session_id=your-session-id" \
  -d '{"data":{"code":"SAVE20"}}'
```

回應：
```json
{
  "success": true,
  "data": {
    "final_total": 104
  }
}
```

---

## 常見問題

**Q: 一次只能套用一張優惠券嗎？**
A: 是的，session 只存一組 coupon_code + coupon_percent。套用新的會覆蓋舊的。

**Q: 如果優惠券被刪除，已套用的購物車會怎樣？**
A: Session 裡已經儲存了 code 和 percent，所以不會受影響。但如果使用者重新整理頁面，可能就無法再套用了。

**Q: `is_enabled` 停用後，已套用的購物車還有效嗎？**
A: 已套用的不受影響（資料已存在 session）。但新的套用請求會被拒絕。
