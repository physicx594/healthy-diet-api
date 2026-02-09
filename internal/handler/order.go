package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"healthy-diet-api/internal/db/sqlc"
	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OrderHandler struct {
	queries *sqlc.Queries
}

func NewOrderHandler(pool *pgxpool.Pool) *OrderHandler {
	return &OrderHandler{
		queries: sqlc.New(pool),
	}
}

// orderResponse 將 sqlc Order 轉成前端期望的 JSON 格式
func orderResponse(o sqlc.Order) gin.H {
	var products interface{}
	json.Unmarshal(o.Products, &products)

	return gin.H{
		"id":          uuid.UUID(o.ID.Bytes).String(),
		"name":        o.Name,
		"email":       o.Email,
		"tel":         o.Tel,
		"address":     o.Address,
		"message":     o.Message,
		"products":    products,
		"total":       o.Total,
		"final_total": o.FinalTotal,
		"is_paid":     o.IsPaid,
		"create_at":   o.CreateAt,
	}
}

type createOrderRequest struct {
	Data struct {
		User struct {
			Name    string `json:"name"`
			Email   string `json:"email"`
			Tel     string `json:"tel"`
			Address string `json:"address"`
		} `json:"user"`
		Message string `json:"message"`
	} `json:"data"`
}

// CreateOrder 建立訂單（從購物車快照）
func (h *OrderHandler) CreateOrder(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	var req createOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	ctx := c.Request.Context()

	// 取得 session（含優惠券資訊）
	session, err := h.queries.GetSession(ctx, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢 session 失敗")
		return
	}

	// 取得購物車品項
	items, err := h.queries.ListCartItems(ctx, sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢購物車失敗")
		return
	}

	if len(items) == 0 {
		errorResponse(c, http.StatusBadRequest, "購物車是空的")
		return
	}

	// 快照購物車 → 建立 products JSONB（keyed object）
	productsJSON, total, finalTotal := service.BuildOrderProducts(items, session.CouponCode, session.CouponPercent)

	// 建立訂單
	order, err := h.queries.CreateOrder(ctx, sqlc.CreateOrderParams{
		Name:       req.Data.User.Name,
		Email:      req.Data.User.Email,
		Tel:        req.Data.User.Tel,
		Address:    req.Data.User.Address,
		Message:    req.Data.Message,
		Products:   productsJSON,
		Total:      int32(total),
		FinalTotal: int32(finalTotal),
		IsPaid:     false,
		CreateAt:   time.Now().Unix(),
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "建立訂單失敗")
		return
	}

	// 清空購物車 + session 優惠券
	h.queries.ClearCart(ctx, sessionID)
	h.queries.ClearSessionCoupon(ctx, sessionID)

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"orderId": uuid.UUID(order.ID.Bytes).String(),
	})
}

// GetOrder 查詢訂單
func (h *OrderHandler) GetOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的訂單 ID")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	order, err := h.queries.GetOrder(c.Request.Context(), pgID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "找不到訂單")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"order":   orderResponse(order),
	})
}

// PayOrder 確認付款
func (h *OrderHandler) PayOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的訂單 ID")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	order, err := h.queries.UpdateOrderPaid(c.Request.Context(), sqlc.UpdateOrderPaidParams{
		ID:     pgID,
		IsPaid: true,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "付款確認失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"order":   orderResponse(order),
	})
}

// AdminListOrders 後台訂單列表（分頁）
func (h *OrderHandler) AdminListOrders(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	offset := service.CalcOffset(page)

	ctx := c.Request.Context()

	totalCount, err := h.queries.CountOrders(ctx)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	orders, err := h.queries.ListOrders(ctx, sqlc.ListOrdersParams{
		Limit:  int32(service.PageSize),
		Offset: int32(offset),
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	pagination := service.CalcPagination(totalCount, page, "")

	var items []gin.H
	for _, o := range orders {
		items = append(items, orderResponse(o))
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"orders":     items,
		"pagination": pagination,
	})
}

// AdminUpdateOrder 後台更新訂單狀態
func (h *OrderHandler) AdminUpdateOrder(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的訂單 ID")
		return
	}

	var req struct {
		IsPaid bool `json:"is_paid"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	order, err := h.queries.UpdateOrderPaid(c.Request.Context(), sqlc.UpdateOrderPaidParams{
		ID:     pgID,
		IsPaid: req.IsPaid,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "更新訂單失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"order":   orderResponse(order),
	})
}
