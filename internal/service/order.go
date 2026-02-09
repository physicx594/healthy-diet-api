package service

import (
	"encoding/json"

	"healthy-diet-api/internal/db/sqlc"

	"github.com/google/uuid"
)

// CartItemSnapshot 購物車品項快照（存入訂單的格式）
type CartItemSnapshot struct {
	ID         string      `json:"id"`
	ProductID  string      `json:"product_id"`
	Product    interface{} `json:"product"`
	Qty        int32       `json:"qty"`
	Total      int         `json:"total"`
	FinalTotal int         `json:"final_total"`
	Coupon     interface{} `json:"coupon,omitempty"`
}

// BuildOrderProducts 將購物車品項轉成訂單的 products JSONB（keyed object）
// 格式：{ [productId]: CartItemSnapshot }
func BuildOrderProducts(items []sqlc.ListCartItemsRow, couponCode string, couponPercent int32) ([]byte, int, int) {
	productsMap := make(map[string]CartItemSnapshot)
	var total int

	for _, item := range items {
		var imageURL interface{}
		json.Unmarshal(item.ImageUrl, &imageURL)
		var options interface{}
		json.Unmarshal(item.Options, &options)

		itemTotal := int(item.Price) * int(item.Qty)
		total += itemTotal

		itemFinalTotal := itemTotal
		if couponPercent > 0 {
			itemFinalTotal = CalcFinalTotal(itemTotal, int(couponPercent))
		}

		productID := uuid.UUID(item.ProductID.Bytes).String()

		snapshot := CartItemSnapshot{
			ID:         uuid.UUID(item.ID.Bytes).String(),
			ProductID:  productID,
			Product: map[string]interface{}{
				"id":           uuid.UUID(item.ProductID2.Bytes).String(),
				"title":        item.Title,
				"category":     item.Category,
				"origin_price": item.OriginPrice,
				"price":        item.Price,
				"unit":         item.Unit,
				"description":  item.Description,
				"content":      item.Content,
				"is_enabled":   item.IsEnabled,
				"imageUrl":     imageURL,
				"options":      options,
			},
			Qty:        item.Qty,
			Total:      itemTotal,
			FinalTotal: itemFinalTotal,
		}

		if couponCode != "" {
			snapshot.Coupon = map[string]interface{}{
				"code":    couponCode,
				"percent": couponPercent,
			}
		}

		productsMap[productID] = snapshot
	}

	finalTotal := total
	if couponPercent > 0 {
		finalTotal = CalcFinalTotal(total, int(couponPercent))
	}

	data, _ := json.Marshal(productsMap)
	return data, total, finalTotal
}
