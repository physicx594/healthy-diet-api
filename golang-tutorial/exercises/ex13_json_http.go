// ============================================
// Ex13: JSON 處理與 HTTP
// ============================================
// 執行方式: go run ex13_json_http.go
// 啟動後訪問 http://localhost:9090
//
// 學習重點:
//   - JSON 編碼與解碼
//   - struct tag 控制 JSON 欄位名
//   - 簡單的 HTTP server（不用框架）
//   - 對比你專案中使用的 Gin 框架

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
)

// === Struct 與 JSON Tag ===
type Product struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Price       int    `json:"price"`
	OriginPrice int    `json:"origin_price"`
	IsEnabled   bool   `json:"is_enabled"`
	Secret      string `json:"-"` // - 表示不會出現在 JSON 中
}

type APIResponse struct {
	Success  bool        `json:"success"`
	Message  string      `json:"message,omitempty"` // omitempty: 空值時省略
	Data     interface{} `json:"data,omitempty"`
}

// 模擬資料庫
var products = []Product{
	{ID: 1, Title: "有機沙拉", Price: 120, OriginPrice: 150, IsEnabled: true, Secret: "internal"},
	{ID: 2, Title: "雞胸肉", Price: 200, OriginPrice: 250, IsEnabled: true, Secret: "internal"},
	{ID: 3, Title: "燕麥奶", Price: 65, OriginPrice: 80, IsEnabled: false, Secret: "internal"},
}

func main() {
	// === Part 1: JSON 操作 ===
	fmt.Println("=== JSON 編碼與解碼 ===\n")

	// struct → JSON (Marshal)
	p := Product{ID: 1, Title: "有機沙拉", Price: 120, OriginPrice: 150, IsEnabled: true, Secret: "不會出現"}
	jsonBytes, err := json.Marshal(p)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Marshal:       %s\n", jsonBytes)

	// 漂亮印出 (MarshalIndent)
	prettyJSON, _ := json.MarshalIndent(p, "", "  ")
	fmt.Printf("MarshalIndent:\n%s\n", prettyJSON)

	// JSON → struct (Unmarshal)
	jsonStr := `{"id":2,"title":"鮭魚","price":350,"origin_price":400,"is_enabled":true}`
	var p2 Product
	if err := json.Unmarshal([]byte(jsonStr), &p2); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\nUnmarshal: %+v\n", p2)

	// JSON → map（不知道結構時使用）
	var data map[string]interface{}
	json.Unmarshal([]byte(jsonStr), &data)
	fmt.Printf("Map: title=%v, price=%v\n", data["title"], data["price"])

	// === omitempty 的效果 ===
	fmt.Println("\n--- omitempty ---")
	resp1 := APIResponse{Success: true, Data: products}
	resp2 := APIResponse{Success: false, Message: "找不到商品"}

	j1, _ := json.MarshalIndent(resp1, "", "  ")
	j2, _ := json.MarshalIndent(resp2, "", "  ")
	fmt.Printf("有 data, 無 message:\n%s\n", j1)
	fmt.Printf("有 message, 無 data:\n%s\n", j2)

	// === Slice 的 JSON ===
	fmt.Println("--- Slice JSON ---")
	var nilSlice []Product   // JSON: null
	emptySlice := []Product{} // JSON: []

	j3, _ := json.Marshal(nilSlice)
	j4, _ := json.Marshal(emptySlice)
	fmt.Printf("nil slice JSON:  %s\n", j3)
	fmt.Printf("empty slice JSON: %s\n", j4)
	fmt.Println("→ API 回傳時要用空 slice，不要用 nil！")

	// === Part 2: 簡易 HTTP Server ===
	fmt.Println("\n=== 啟動 HTTP Server ===")
	fmt.Println("用標準庫 net/http（你的專案用的是 Gin 框架，更方便）")

	// 註冊路由
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/api/products", handleProducts)
	http.HandleFunc("/api/health", handleHealth)

	fmt.Println("伺服器啟動: http://localhost:9090")
	fmt.Println("路由:")
	fmt.Println("  GET /              → 首頁")
	fmt.Println("  GET /api/products  → 商品列表")
	fmt.Println("  GET /api/health    → 健康檢查")
	fmt.Println("\n按 Ctrl+C 停止伺服器")

	log.Fatal(http.ListenAndServe(":9090", nil))
}

// === HTTP Handler ===

func handleHome(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "歡迎來到 Go HTTP Server！\n\n")
	fmt.Fprintf(w, "試試: /api/products\n")
	fmt.Fprintf(w, "試試: /api/health\n")
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	// 只接受 GET
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, APIResponse{
			Success: false,
			Message: "只接受 GET 請求",
		})
		return
	}

	// 只回傳啟用的商品
	var enabled []Product
	for _, p := range products {
		if p.IsEnabled {
			enabled = append(enabled, p)
		}
	}
	if enabled == nil {
		enabled = []Product{} // 避免回傳 null
	}

	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Data:    enabled,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "OK",
	})
}

// 共用的 JSON 回應函式
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

// ========== 練習題 ==========
// 練習 1: 新增一個 POST /api/products 的 handler
//         接收 JSON body 並新增商品到 products slice
// 練習 2: 新增一個 GET /api/products?enabled=true 的篩選功能
// 練習 3: 對比看看你專案中 handler/product.go 用 Gin 怎麼寫的
//
// Gin 版本（你的專案）:
//   func (h *ProductHandler) ListProducts(c *gin.Context) {
//       c.JSON(http.StatusOK, gin.H{"success": true, "products": items})
//   }
//
// 標準庫版本（這個檔案）:
//   func handleProducts(w http.ResponseWriter, r *http.Request) {
//       writeJSON(w, http.StatusOK, APIResponse{Success: true, Data: enabled})
//   }
//
// Gin 幫你簡化了很多！
