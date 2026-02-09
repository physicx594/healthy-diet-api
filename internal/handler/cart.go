package handler

import (
	"encoding/json"
	"net/http"

	"healthy-diet-api/internal/db/sqlc"
	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CartHandler struct {
	queries *sqlc.Queries
}

func NewCartHandler(pool *pgxpool.Pool) *CartHandler {
	return &CartHandler{
		queries: sqlc.New(pool),
	}
}

// parseSessionID 從 gin context 取出 session_id 並轉成 pgtype.UUID
func parseSessionID(c *gin.Context) (pgtype.UUID, error) {
	sessionIDStr, _ := c.Get("session_id")
	parsed, err := uuid.Parse(sessionIDStr.(string))
	if err != nil {
		return pgtype.UUID{}, err
	}
	return pgtype.UUID{Bytes: parsed, Valid: true}, nil
}

// buildCartResponse 組裝購物車回應
func (h *CartHandler) buildCartResponse(c *gin.Context, sessionID pgtype.UUID) (gin.H, error) {
	// 取得 session（有優惠券資訊）
	session, err := h.queries.GetSession(c.Request.Context(), sessionID)
	if err != nil {
		return nil, err
	}

	// 取得購物車品項（含商品資料）
	items, err := h.queries.ListCartItems(c.Request.Context(), sessionID)
	if err != nil {
		return nil, err
	}

	var carts []gin.H
	var total int

	for _, item := range items {
		var imageURL interface{}
		json.Unmarshal(item.ImageUrl, &imageURL)
		var options interface{}
		json.Unmarshal(item.Options, &options)

		itemTotal := int(item.Price) * int(item.Qty)
		total += itemTotal

		// 計算單品折扣
		itemFinalTotal := itemTotal
		if session.CouponPercent > 0 {
			itemFinalTotal = service.CalcFinalTotal(itemTotal, int(session.CouponPercent))
		}

		cartItem := gin.H{
			"id":         uuid.UUID(item.ID.Bytes).String(),
			"product_id": uuid.UUID(item.ProductID.Bytes).String(),
			"product": gin.H{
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
			"qty":         item.Qty,
			"total":       itemTotal,
			"final_total": itemFinalTotal,
		}

		// 有優惠券就加上優惠券資訊
		if session.CouponCode != "" {
			cartItem["coupon"] = gin.H{
				"code":    session.CouponCode,
				"percent": session.CouponPercent,
			}
		}

		carts = append(carts, cartItem)
	}

	if carts == nil {
		carts = []gin.H{}
	}

	finalTotal := total
	if session.CouponPercent > 0 {
		finalTotal = service.CalcFinalTotal(total, int(session.CouponPercent))
	}

	return gin.H{
		"carts":       carts,
		"total":       total,
		"final_total": finalTotal,
	}, nil
}

// GetCart 取得購物車
func (h *CartHandler) GetCart(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	data, err := h.buildCartResponse(c, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "取得購物車失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    data,
	})
}

type addCartRequest struct {
	Data struct {
		ProductID string `json:"product_id"`
		Qty       int32  `json:"qty"`
	} `json:"data"`
}

// AddToCart 加入商品到購物車
func (h *CartHandler) AddToCart(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	var req addCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	productUUID, err := uuid.Parse(req.Data.ProductID)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的商品 ID")
		return
	}

	qty := req.Data.Qty
	if qty <= 0 {
		qty = 1
	}

	_, err = h.queries.AddCartItem(c.Request.Context(), sqlc.AddCartItemParams{
		SessionID: sessionID,
		ProductID: pgtype.UUID{Bytes: productUUID, Valid: true},
		Qty:       qty,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "加入購物車失敗")
		return
	}

	data, err := h.buildCartResponse(c, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "取得購物車失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "已加入購物車",
		"data":    data,
	})
}

type updateCartRequest struct {
	Data struct {
		ProductID string `json:"product_id"`
		Qty       int32  `json:"qty"`
	} `json:"data"`
}

// UpdateCartItem 更新購物車品項數量
func (h *CartHandler) UpdateCartItem(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	cartItemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的購物車品項 ID")
		return
	}

	var req updateCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	if req.Data.Qty <= 0 {
		errorResponse(c, http.StatusBadRequest, "數量必須大於 0")
		return
	}

	_, err = h.queries.UpdateCartItemQty(c.Request.Context(), sqlc.UpdateCartItemQtyParams{
		ID:  pgtype.UUID{Bytes: cartItemID, Valid: true},
		Qty: req.Data.Qty,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "更新購物車失敗")
		return
	}

	data, err := h.buildCartResponse(c, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "取得購物車失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "已更新購物車",
		"data":    data,
	})
}

// DeleteCartItem 刪除單一購物車品項
func (h *CartHandler) DeleteCartItem(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	cartItemID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的購物車品項 ID")
		return
	}

	if err := h.queries.DeleteCartItem(c.Request.Context(), pgtype.UUID{Bytes: cartItemID, Valid: true}); err != nil {
		errorResponse(c, http.StatusInternalServerError, "刪除購物車品項失敗")
		return
	}

	data, err := h.buildCartResponse(c, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "取得購物車失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "已刪除購物車品項",
		"data":    data,
	})
}

// ClearCart 清空購物車
func (h *CartHandler) ClearCart(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	if err := h.queries.ClearCart(c.Request.Context(), sessionID); err != nil {
		errorResponse(c, http.StatusInternalServerError, "清空購物車失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "購物車已清空",
	})
}
