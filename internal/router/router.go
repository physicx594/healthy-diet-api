package router

import (
	"healthy-diet-api/internal/config"
	"healthy-diet-api/internal/handler"
	"healthy-diet-api/internal/middleware"
	"healthy-diet-api/internal/service"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

func Setup(pool *pgxpool.Pool, cfg *config.Config) *gin.Engine {
	r := gin.Default()

	// 全域中介層
	r.Use(middleware.CORSMiddleware(cfg.CORSOrigin))
	r.Use(middleware.LoggerMiddleware())

	// 建立 service
	authService := service.NewAuthService(cfg.JWTSecret)

	// 建立 handler
	authHandler := handler.NewAuthHandler(pool, authService)
	productHandler := handler.NewProductHandler(pool)
	cartHandler := handler.NewCartHandler(pool)
	couponHandler := handler.NewCouponHandler(pool)
	orderHandler := handler.NewOrderHandler(pool)
	uploadHandler := handler.NewUploadHandler(pool, cfg.UploadDir)

	// --- 公開路由 ---

	// 管理員登入（不需要 token）
	r.POST("/admin/signin", authHandler.SignIn)

	// API 路由群組
	api := r.Group("/api")

	// 需要 session 的公開路由（購物車等）
	api.Use(middleware.SessionMiddleware(pool))

	// 前台商品路由（公開，不需要認證）
	api.GET("/products", productHandler.ListProducts)
	api.GET("/products/all", productHandler.ListAllProducts)
	api.GET("/product/:id", productHandler.GetProduct)

	// 購物車路由（公開，用 session 識別）
	api.GET("/cart", cartHandler.GetCart)
	api.POST("/cart", cartHandler.AddToCart)
	api.PUT("/cart/:id", cartHandler.UpdateCartItem)
	api.DELETE("/cart/:id", cartHandler.DeleteCartItem)
	api.DELETE("/carts", cartHandler.ClearCart)

	// 優惠券路由（公開）
	api.POST("/coupon", couponHandler.ApplyCoupon)

	// 訂單路由（公開）
	api.POST("/order", orderHandler.CreateOrder)
	api.GET("/order/:id", orderHandler.GetOrder)
	api.POST("/pay/:id", orderHandler.PayOrder)

	// --- 需要認證的路由 ---

	// token 檢查
	api.POST("/user/check", middleware.AuthMiddleware(authService), authHandler.CheckUser)

	// 管理員路由群組
	admin := api.Group("/admin")
	admin.Use(middleware.AuthMiddleware(authService))

	// 後台商品管理
	admin.GET("/products", productHandler.AdminListProducts)
	admin.POST("/product", productHandler.AdminCreateProduct)
	admin.PUT("/product/:id", productHandler.AdminUpdateProduct)
	admin.DELETE("/product/:id", productHandler.AdminDeleteProduct)

	// 後台優惠券管理
	admin.GET("/coupons", couponHandler.AdminListCoupons)
	admin.POST("/coupon", couponHandler.AdminCreateCoupon)
	admin.PUT("/coupon/:id", couponHandler.AdminUpdateCoupon)
	admin.DELETE("/coupon/:id", couponHandler.AdminDeleteCoupon)

	// 後台訂單管理
	admin.GET("/orders", orderHandler.AdminListOrders)
	admin.PUT("/order/:id", orderHandler.AdminUpdateOrder)

	// 後台圖片上傳管理
	admin.POST("/upload", uploadHandler.UploadImage)
	admin.GET("/upload", uploadHandler.ListImages)
	admin.DELETE("/upload/:id", uploadHandler.DeleteImage)

	// 靜態檔案（圖片上傳）
	r.Static("/uploads", cfg.UploadDir)

	return r
}
