// ============================================
// Ex06: Struct — Go 的核心資料結構
// ============================================
// 執行方式: go run ex06_structs.go
//
// 學習重點:
//   - 定義與使用 struct
//   - struct 方法 (method)
//   - 值接收器 vs 指標接收器
//   - struct 嵌入 (embedding)
//   - struct tag（JSON 標籤）

package main

import (
	"encoding/json"
	"fmt"
)

// === 定義 Struct ===

// Product 商品（對應你專案裡的 Product）
type Product struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Category    string  `json:"category"`
	Price       int     `json:"price"`
	OriginPrice int     `json:"origin_price"`
	Unit        string  `json:"unit"`
	Description string  `json:"description"`
	IsEnabled   bool    `json:"is_enabled"`
}

// User 使用者
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Age   int    `json:"age"`
}

// === 方法 (Method) ===
// 值接收器：不會修改原始 struct
func (p Product) DisplayPrice() string {
	return fmt.Sprintf("%s: $%d (原價 $%d)", p.Title, p.Price, p.OriginPrice)
}

func (p Product) Discount() float64 {
	if p.OriginPrice == 0 {
		return 0
	}
	return float64(p.Price) / float64(p.OriginPrice) * 100
}

// 指標接收器：會修改原始 struct
func (p *Product) Enable() {
	p.IsEnabled = true
}

func (p *Product) Disable() {
	p.IsEnabled = false
}

func (p *Product) ApplyDiscount(percent float64) {
	p.Price = int(float64(p.OriginPrice) * percent / 100)
}

// === Struct 嵌入 (Embedding) ===
// Go 沒有繼承，但可以用嵌入達到類似效果

type Timestamp struct {
	CreatedAt string
	UpdatedAt string
}

type Order struct {
	Timestamp // 嵌入 Timestamp（匿名欄位）
	ID        string
	UserID    string
	Total     int
	Status    string
}

func main() {
	// === 建立 Struct ===
	fmt.Println("--- 建立 Struct ---")

	// 方式 1: 指定欄位名稱（推薦）
	p1 := Product{
		Title:       "有機沙拉",
		Category:    "蔬菜",
		Price:       120,
		OriginPrice: 150,
		Unit:        "份",
		IsEnabled:   true,
	}
	fmt.Printf("%+v\n", p1) // %+v 會印出欄位名稱

	// 方式 2: 用 new（回傳指標）
	p2 := new(Product)
	p2.Title = "鮮果汁"
	p2.Price = 80
	fmt.Printf("%+v\n", *p2)

	// 方式 3: 取地址
	p3 := &Product{
		Title: "雞胸肉",
		Price: 200,
	}
	fmt.Printf("p3 是指標: %v\n", p3)

	// === 使用方法 ===
	fmt.Println("\n--- 方法呼叫 ---")
	fmt.Println(p1.DisplayPrice())
	fmt.Printf("折扣: %.0f%%\n", p1.Discount())

	// 指標接收器方法
	p1.Disable()
	fmt.Printf("停用後: IsEnabled=%t\n", p1.IsEnabled)

	p1.Enable()
	p1.ApplyDiscount(70) // 打七折
	fmt.Println("打七折後:", p1.DisplayPrice())

	// === Struct 嵌入 ===
	fmt.Println("\n--- Struct 嵌入 ---")
	order := Order{
		ID:     "ORD-001",
		UserID: "USR-001",
		Total:  1500,
		Status: "pending",
		Timestamp: Timestamp{
			CreatedAt: "2025-01-01",
			UpdatedAt: "2025-01-01",
		},
	}
	// 可以直接存取嵌入的欄位
	fmt.Printf("訂單: %s, 建立於: %s\n", order.ID, order.CreatedAt)

	// === JSON 序列化 ===
	fmt.Println("\n--- JSON 序列化 ---")

	// struct → JSON
	jsonBytes, err := json.MarshalIndent(p1, "", "  ")
	if err != nil {
		fmt.Printf("序列化失敗: %s\n", err)
		return
	}
	fmt.Println(string(jsonBytes))

	// JSON → struct
	jsonStr := `{"title":"燕麥奶","category":"飲品","price":65,"origin_price":80,"is_enabled":true}`
	var p4 Product
	if err := json.Unmarshal([]byte(jsonStr), &p4); err != nil {
		fmt.Printf("反序列化失敗: %s\n", err)
		return
	}
	fmt.Printf("從 JSON 解析: %+v\n", p4)

	// === Struct 比較 ===
	fmt.Println("\n--- Struct 比較 ---")
	a := User{Name: "Alice", Email: "alice@test.com", Age: 25}
	b := User{Name: "Alice", Email: "alice@test.com", Age: 25}
	fmt.Printf("a == b: %t\n", a == b) // true（所有欄位相等）

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 定義一個 CartItem struct，包含 ProductID, Quantity, Price
	//         並寫一個 Subtotal() 方法計算小計
	item := CartItem{
		ProductID: "P001",
		Quantity:  3,
		Price:     120,
	}
	fmt.Printf("購物車項目 %s: 數量=%d, 小計=$%d\n",
		item.ProductID, item.Quantity, item.Subtotal())

	// 練習 2: 定義一個 Cart struct，包含多個 CartItem
	//         並寫一個 Total() 方法計算總金額
	cart := Cart{
		Items: []CartItem{
			{ProductID: "P001", Quantity: 2, Price: 120},
			{ProductID: "P002", Quantity: 1, Price: 200},
			{ProductID: "P003", Quantity: 3, Price: 80},
		},
	}
	fmt.Printf("購物車總金額: $%d\n", cart.Total())
}

// --- 練習題答案 ---

type CartItem struct {
	ProductID string `json:"product_id"`
	Quantity  int    `json:"quantity"`
	Price     int    `json:"price"`
}

func (c CartItem) Subtotal() int {
	return c.Quantity * c.Price
}

type Cart struct {
	Items []CartItem `json:"items"`
}

func (c Cart) Total() int {
	total := 0
	for _, item := range c.Items {
		total += item.Subtotal()
	}
	return total
}
