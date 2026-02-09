package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"healthy-diet-api/internal/db/sqlc"
	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductHandler struct {
	queries *sqlc.Queries
}

func NewProductHandler(pool *pgxpool.Pool) *ProductHandler {
	return &ProductHandler{
		queries: sqlc.New(pool),
	}
}

// productResponse 將 sqlc Product 轉成前端期望的 JSON 格式
func productResponse(p sqlc.Product) gin.H {
	// 解析 JSONB 欄位
	var imageURL interface{}
	json.Unmarshal(p.ImageUrl, &imageURL)

	var options interface{}
	json.Unmarshal(p.Options, &options)

	return gin.H{
		"id":           uuid.UUID(p.ID.Bytes).String(),
		"title":        p.Title,
		"category":     p.Category,
		"origin_price": p.OriginPrice,
		"price":        p.Price,
		"unit":         p.Unit,
		"description":  p.Description,
		"content":      p.Content,
		"is_enabled":   p.IsEnabled,
		"imageUrl":     imageURL,
		"options":      options,
	}
}

// ListProducts 前台商品列表（分頁，只顯示啟用的商品）
func (h *ProductHandler) ListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	category := c.Query("category")
	offset := service.CalcOffset(page)

	var products []sqlc.Product
	var totalCount int64
	var err error

	ctx := c.Request.Context()

	if category != "" {
		totalCount, err = h.queries.CountEnabledProductsByCategory(ctx, category)
		if err != nil {
			errorResponse(c, http.StatusInternalServerError, "查詢失敗")
			return
		}
		products, err = h.queries.ListProductsByCategory(ctx, sqlc.ListProductsByCategoryParams{
			Limit:    int32(service.PageSize),
			Offset:   int32(offset),
			Category: category,
		})
	} else {
		totalCount, err = h.queries.CountEnabledProducts(ctx)
		if err != nil {
			errorResponse(c, http.StatusInternalServerError, "查詢失敗")
			return
		}
		products, err = h.queries.ListProducts(ctx, sqlc.ListProductsParams{
			Limit:  int32(service.PageSize),
			Offset: int32(offset),
		})
	}

	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	pagination := service.CalcPagination(totalCount, page, category)

	var items []gin.H
	for _, p := range products {
		items = append(items, productResponse(p))
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"products":   items,
		"pagination": pagination,
	})
}

// ListAllProducts 前台取得全部啟用商品
func (h *ProductHandler) ListAllProducts(c *gin.Context) {
	products, err := h.queries.ListAllProducts(c.Request.Context())
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	var items []gin.H
	for _, p := range products {
		items = append(items, productResponse(p))
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":  true,
		"products": items,
	})
}

// GetProduct 取得單一商品詳情
func (h *ProductHandler) GetProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的商品 ID")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	product, err := h.queries.GetProduct(c.Request.Context(), pgID)
	if err != nil {
		errorResponse(c, http.StatusNotFound, "找不到商品")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": productResponse(product),
	})
}

// AdminListProducts 後台商品列表（分頁，包含停用的商品）
func (h *ProductHandler) AdminListProducts(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	offset := service.CalcOffset(page)

	ctx := c.Request.Context()

	totalCount, err := h.queries.CountAllProducts(ctx)
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	products, err := h.queries.ListAdminProducts(ctx, sqlc.ListAdminProductsParams{
		Limit:  int32(service.PageSize),
		Offset: int32(offset),
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "查詢失敗")
		return
	}

	pagination := service.CalcPagination(totalCount, page, "")

	var items []gin.H
	for _, p := range products {
		items = append(items, productResponse(p))
	}
	if items == nil {
		items = []gin.H{}
	}

	c.JSON(http.StatusOK, gin.H{
		"success":    true,
		"products":   items,
		"pagination": pagination,
	})
}

// productRequest 建立/更新商品的 request body
type productRequest struct {
	Data struct {
		Title       string      `json:"title"`
		Category    string      `json:"category"`
		OriginPrice int32       `json:"origin_price"`
		Price       int32       `json:"price"`
		Unit        string      `json:"unit"`
		Description string      `json:"description"`
		Content     string      `json:"content"`
		IsEnabled   int32       `json:"is_enabled"`
		ImageURL    interface{} `json:"imageUrl"`
		Options     interface{} `json:"options"`
	} `json:"data"`
}

// AdminCreateProduct 後台新增商品
func (h *ProductHandler) AdminCreateProduct(c *gin.Context) {
	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	imageURLBytes, _ := json.Marshal(req.Data.ImageURL)
	if req.Data.ImageURL == nil {
		imageURLBytes = []byte("[]")
	}

	optionsBytes, _ := json.Marshal(req.Data.Options)
	if req.Data.Options == nil {
		optionsBytes = []byte("{}")
	}

	product, err := h.queries.CreateProduct(c.Request.Context(), sqlc.CreateProductParams{
		Title:       req.Data.Title,
		Category:    req.Data.Category,
		OriginPrice: req.Data.OriginPrice,
		Price:       req.Data.Price,
		Unit:        req.Data.Unit,
		Description: req.Data.Description,
		Content:     req.Data.Content,
		IsEnabled:   req.Data.IsEnabled,
		ImageUrl:    imageURLBytes,
		Options:     optionsBytes,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "新增商品失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": productResponse(product),
	})
}

// AdminUpdateProduct 後台更新商品
func (h *ProductHandler) AdminUpdateProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的商品 ID")
		return
	}

	var req productRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errorResponse(c, http.StatusBadRequest, "請求格式錯誤")
		return
	}

	imageURLBytes, _ := json.Marshal(req.Data.ImageURL)
	if req.Data.ImageURL == nil {
		imageURLBytes = []byte("[]")
	}

	optionsBytes, _ := json.Marshal(req.Data.Options)
	if req.Data.Options == nil {
		optionsBytes = []byte("{}")
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	product, err := h.queries.UpdateProduct(c.Request.Context(), sqlc.UpdateProductParams{
		ID:          pgID,
		Title:       req.Data.Title,
		Category:    req.Data.Category,
		OriginPrice: req.Data.OriginPrice,
		Price:       req.Data.Price,
		Unit:        req.Data.Unit,
		Description: req.Data.Description,
		Content:     req.Data.Content,
		IsEnabled:   req.Data.IsEnabled,
		ImageUrl:    imageURLBytes,
		Options:     optionsBytes,
	})
	if err != nil {
		errorResponse(c, http.StatusInternalServerError, "更新商品失敗")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"product": productResponse(product),
	})
}

// AdminDeleteProduct 後台刪除商品
func (h *ProductHandler) AdminDeleteProduct(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		errorResponse(c, http.StatusBadRequest, "無效的商品 ID")
		return
	}

	pgID := pgtype.UUID{Bytes: id, Valid: true}
	if err := h.queries.DeleteProduct(c.Request.Context(), pgID); err != nil {
		errorResponse(c, http.StatusInternalServerError, "刪除商品失敗")
		return
	}

	successMessageResponse(c, "商品已刪除")
}
