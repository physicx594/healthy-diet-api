// ============================================
// Ex02: 變數與型別
// ============================================
// 執行方式: go run ex02_variables.go
//
// 學習重點:
//   - var 宣告 vs := 短宣告
//   - 基本型別: int, float64, string, bool
//   - 零值 (zero value)
//   - 常數 (const)
//   - 型別轉換

package main

import "fmt"

func main() {
	// === 宣告變數的三種方式 ===

	// 方式 1: var 完整宣告
	var name string = "David"

	// 方式 2: var 省略型別（自動推斷）
	var age = 25

	// 方式 3: 短宣告（最常用，只能在函式內使用）
	city := "Taipei"

	fmt.Printf("name=%s, age=%d, city=%s\n", name, age, city)

	// === 零值 (Zero Value) ===
	// Go 的變數宣告後如果沒有賦值，會有預設的零值
	var (
		defaultInt    int     // 0
		defaultFloat  float64 // 0.0
		defaultString string  // ""（空字串）
		defaultBool   bool    // false
	)
	fmt.Println("\n--- 零值 ---")
	fmt.Printf("int: %d, float64: %f, string: %q, bool: %t\n",
		defaultInt, defaultFloat, defaultString, defaultBool)

	// === 基本型別 ===
	var (
		// 整數
		a int   = 42    // 平台相關（32 或 64 位元）
		b int32 = 42    // 32 位元整數
		c int64 = 42    // 64 位元整數（資料庫常用）

		// 浮點數
		pi float64 = 3.14159

		// 布林
		isEnabled bool = true

		// 字串（UTF-8 編碼）
		greeting string = "你好世界"
	)
	fmt.Println("\n--- 基本型別 ---")
	fmt.Printf("a=%d, b=%d, c=%d\n", a, b, c)
	fmt.Printf("pi=%f, isEnabled=%t, greeting=%s\n", pi, isEnabled, greeting)

	// === 型別轉換 ===
	// Go 不會自動轉型，必須明確轉換
	x := 10
	y := 3
	// result := x / y         // 整數除法 = 3
	result := float64(x) / float64(y) // 浮點除法 = 3.333...
	fmt.Printf("\n10 / 3 = %f\n", result)

	// int 與 int32 不能直接運算
	price := int32(100)
	quantity := 5 // int 型別
	total := int(price) * quantity
	fmt.Printf("total = %d\n", total)

	// === 常數 ===
	const (
		PageSize   = 10
		APIVersion = "v1"
		MaxRetries = 3
	)
	fmt.Printf("\nPageSize=%d, APIVersion=%s\n", PageSize, APIVersion)

	// iota: 自動遞增的常數
	const (
		StatusPending  = iota // 0
		StatusActive          // 1
		StatusDisabled        // 2
	)
	fmt.Printf("Pending=%d, Active=%d, Disabled=%d\n",
		StatusPending, StatusActive, StatusDisabled)

	// ========== 練習題 ==========

	// 練習 1: 宣告一個商品的所有欄位
	productName := "有機沙拉"
	productPrice := 150
	productEnabled := true
	fmt.Printf("\n商品: %s, 價格: %d, 啟用: %t\n",
		productName, productPrice, productEnabled)

	// 練習 2: 計算 BMI（體重(kg) / 身高(m)的平方）
	weight := 70.0  // kg
	height := 1.75  // m
	bmi := weight / (height * height)
	fmt.Printf("BMI = %.1f\n", bmi)

	// 練習 3: 交換兩個變數的值（Go 有很簡潔的寫法）
	p, q := 10, 20
	fmt.Printf("交換前: p=%d, q=%d\n", p, q)
	p, q = q, p // Go 的多重賦值！
	fmt.Printf("交換後: p=%d, q=%d\n", p, q)

	// 挑戰: 定義一組用 iota 的常數來表示訂單狀態
	// (待處理、處理中、已出貨、已完成、已取消)
}
