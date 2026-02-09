package handler

import (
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

type CouponHandler struct {
	queries *sqlc.Queries
}

func NewCouponHandler(pool *pgxpool.Pool) *CouponHandler {
	return &CouponHandler{
		queries: sqlc.New(pool),
	}
}

// couponResponse 將 sqlc Coupon 轉成前端期望的 JSON 格式
func couponResponse(c sqlc.Coupon) gin.H {
	return gin.H{
		"id":         uuid.UUID(c.ID.Bytes).String(),
		"title":      c.Title,
		"code":       c.Code,
		"percent":    c.Percent,
		"is_enabled": c.IsEnabled,
		"due_date":   c.DueDate,
	}
}

// ApplyCoupon 前台套用優惠券
func (h *CouponHandler) ApplyCoupon(c *gin.Context) {
	sessionID, err := parseSessionID(c)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的 session")
		return
	}

	var req struct {
		Data struct {
			Code string `json:"code"`
		} `json:"data"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	// 查詢優惠券
	coupon, err := h.queries.GetCouponByCode(c.Request.Context(), req.Data.Code)
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "找不到此優惠券")
		return
	}

	// 檢查是否啟用
	if coupon.IsEnabled != 1 {
		errorResponse(c, http.StatusBadRequest, "此優惠券已停用")
		return
	}

	// 檢查是否過期
	if coupon.DueDate > 0 && coupon.DueDate < time.Now().Unix() {
		errorResponse(c, http.StatusBadRequest, "此優惠券已過期")
		return
	}

	// 把優惠券資訊存到 session
	err = h.queries.UpdateSessionCoupon(c.Request.Context(), sqlc.UpdateSessionCouponParams{
		ID:            sessionID,
		CouponCode:    coupon.Code,
		CouponPercent: coupon.Percent,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "套用優惠券失敗")
		return
	}

	// 計算折扣後金額
	items, err := h.queries.ListCartItems(c.Request.Context(), sessionID)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢購物車失敗")
		return
	}

	var total int
	for _, item := range items {
		total += int(item.Price) * int(item.Qty)
	}

	finalTotal := service.CalcFinalTotal(total, int(coupon.Percent))

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": gin.H{
			"final_total": finalTotal,
		},
	})
}

// AdminListCoupons 後台優惠券列表（分頁）
func (h *CouponHandler) AdminListCoupons(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	offset := service.CalcOffset(page)

	ctx := c.Request.Context()

	totalCount, err := h.queries.CountCoupons(ctx)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	coupons, err := h.queries.ListCoupons(ctx, sqlc.ListCouponsParams{
		Limit:  int32(service.PageSize),
		Offset: int32(offset),
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	pagination := service.CalcPagination(totalCount, page, "")

	var items []gin.H
	for _, cp := range coupons {
		items = append(items, couponResponse(cp))
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"coupons":    items,
		"pagination": pagination,
	})
}

type couponRequest struct {
	Data struct {
		Title     string `json:"title"`
		Code      string `json:"code"`
		Percent   int32  `json:"percent"`
		IsEnabled int32  `json:"is_enabled"`
		DueDate   int64  `json:"due_date"`
	} `json:"data"`
}

// AdminCreateCoupon 後台新增優惠券
func (h *CouponHandler) AdminCreateCoupon(c *gin.Context) {
	var req couponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	coupon, err := h.queries.CreateCoupon(c.Request.Context(), sqlc.CreateCouponParams{
		Title:     req.Data.Title,
		Code:      req.Data.Code,
		Percent:   req.Data.Percent,
		IsEnabled: req.Data.IsEnabled,
		DueDate:   req.Data.DueDate,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "新增優惠券失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"coupon":  couponResponse(coupon),
	})
}

// AdminUpdateCoupon 後台更新優惠券
func (h *CouponHandler) AdminUpdateCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的優惠券 ID")
		return
	}

	var req couponRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	coupon, err := h.queries.UpdateCoupon(c.Request.Context(), sqlc.UpdateCouponParams{
		ID:        pgtype.UUID{Bytes: id, Valid: true},
		Title:     req.Data.Title,
		Code:      req.Data.Code,
		Percent:   req.Data.Percent,
		IsEnabled: req.Data.IsEnabled,
		DueDate:   req.Data.DueDate,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "更新優惠券失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"coupon":  couponResponse(coupon),
	})
}

// AdminDeleteCoupon 後台刪除優惠券
func (h *CouponHandler) AdminDeleteCoupon(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的優惠券 ID")
		return
	}

	if err := h.queries.DeleteCoupon(c.Request.Context(), pgtype.UUID{Bytes: id, Valid: true}); err != nil {
		errorResponse(c, http.StatusInternalServerError, "刪除優惠券失敗")
		return
	}

	successMessageResponse(c, "優惠券已刪除")
}
