// ============================================
// Ex15: Gin 框架基礎 — 你專案使用的框架
// ============================================
// 這個檔案是概念說明 + 範例程式碼
// 直接執行需要安裝 gin: go get github.com/gin-gonic/gin
//
// 學習重點:
//   - Gin 路由設定
//   - 請求參數 (Query, Param, Body)
//   - JSON 回應
//   - Middleware
//   - 對應你專案中的實際程式碼

package main

import "fmt"

func main() {
	fmt.Println("========================================")
	fmt.Println("Gin 框架基礎教學")
	fmt.Println("========================================")

	fmt.Println(`
┌─────────────────────────────────────────────────────────┐
│                    安裝 Gin                              │
├─────────────────────────────────────────────────────────┤
│  go get github.com/gin-gonic/gin                        │
└─────────────────────────────────────────────────────────┘

=== 1. 最簡單的 Gin 程式 ===

  package main

  import "github.com/gin-gonic/gin"

  func main() {
      r := gin.Default()  // 建立路由（含 Logger 和 Recovery middleware）

      r.GET("/hello", func(c *gin.Context) {
          c.JSON(200, gin.H{
              "message": "Hello, World!",
          })
      })

      r.Run(":8080")  // 啟動在 port 8080
  }

=== 2. 路由參數 ===

  // URL 路徑參數
  r.GET("/products/:id", func(c *gin.Context) {
      id := c.Param("id")  // 取得 :id
      c.JSON(200, gin.H{"id": id})
  })
  // 你的專案: handler/product.go → GetProduct

  // Query 參數
  r.GET("/products", func(c *gin.Context) {
      page := c.DefaultQuery("page", "1")    // 有預設值
      category := c.Query("category")         // 沒有預設值
      c.JSON(200, gin.H{"page": page, "category": category})
  })
  // 你的專案: handler/product.go → ListProducts

=== 3. 請求 Body (JSON) ===

  type CreateProductRequest struct {
      Data struct {
          Title    string  ` + "`" + `json:"title" binding:"required"` + "`" + `
          Price    int     ` + "`" + `json:"price" binding:"required,gt=0"` + "`" + `
          Category string  ` + "`" + `json:"category"` + "`" + `
      } ` + "`" + `json:"data"` + "`" + `
  }

  r.POST("/admin/products", func(c *gin.Context) {
      var req CreateProductRequest
      if err := c.ShouldBindJSON(&req); err != nil {
          c.JSON(400, gin.H{"success": false, "message": "格式錯誤"})
          return
      }
      // 使用 req.Data.Title, req.Data.Price ...
      c.JSON(200, gin.H{"success": true})
  })
  // 你的專案: handler/product.go → AdminCreateProduct

=== 4. 路由群組 (Group) ===

  // 公開路由
  api := r.Group("/api")
  {
      api.GET("/products", listProducts)
      api.GET("/products/:id", getProduct)
  }

  // 需要登入的路由
  admin := r.Group("/api/admin")
  admin.Use(authMiddleware())  // 加上驗證 middleware
  {
      admin.GET("/products", adminListProducts)
      admin.POST("/products", adminCreateProduct)
      admin.PUT("/products/:id", adminUpdateProduct)
      admin.DELETE("/products/:id", adminDeleteProduct)
  }
  // 你的專案: router/router.go

=== 5. Middleware ===

  // Middleware 是在 handler 之前/之後執行的函式
  func Logger() gin.HandlerFunc {
      return func(c *gin.Context) {
          start := time.Now()

          c.Next()  // 執行後續的 handler

          duration := time.Since(start)
          log.Printf("%s %s %d %v",
              c.Request.Method,
              c.Request.URL.Path,
              c.Writer.Status(),
              duration,
          )
      }
  }
  // 你的專案: middleware/logger.go

  // 驗證 middleware
  func AuthMiddleware() gin.HandlerFunc {
      return func(c *gin.Context) {
          token := c.GetHeader("Authorization")
          if token == "" {
              c.JSON(401, gin.H{"success": false, "message": "未授權"})
              c.Abort()  // 中斷後續處理
              return
          }
          // 驗證 token...
          c.Set("user_id", userID)  // 把資料傳給後續 handler
          c.Next()
      }
  }
  // 你的專案: middleware/auth.go

=== 6. gin.H 是什麼？ ===

  // gin.H 就是 map[string]any 的別名
  // type H map[string]any

  // 等價寫法:
  c.JSON(200, gin.H{"success": true, "data": products})
  c.JSON(200, map[string]any{"success": true, "data": products})

=== 7. 常見的回應模式 ===

  // 你的專案 handler/response.go 定義了共用回應函式:
  func successResponse(c *gin.Context, data interface{}) {
      c.JSON(200, gin.H{"success": true, "data": data})
  }

  func errorResponse(c *gin.Context, status int, message string) {
      c.JSON(status, gin.H{"success": false, "message": message})
  }

=== 練習建議 ===

  1. 看你專案的 router/router.go 了解路由是怎麼組織的
  2. 看 handler/product.go 了解完整的 CRUD 怎麼寫
  3. 看 middleware/auth.go 了解驗證怎麼做
  4. 試著新增一個新的 API endpoint
`)
}
