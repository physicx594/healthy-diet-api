// ============================================
// Ex03: 條件判斷
// ============================================
// 執行方式: go run ex03_conditions.go
//
// 學習重點:
//   - if / else if / else
//   - if 帶初始化語句
//   - switch 語句
//   - 不需要括號，但大括號必須

package main

import "fmt"

func main() {
	// === 基本 if/else ===
	age := 20

	if age >= 18 {
		fmt.Println("成年人")
	} else {
		fmt.Println("未成年")
	}

	// === if 帶初始化語句 ===
	// Go 的特色：可以在 if 裡面先做一件事，再判斷
	// 這在錯誤處理中非常常見！
	if score := 85; score >= 90 {
		fmt.Println("優秀")
	} else if score >= 70 {
		fmt.Println("良好") // 會印出這個
	} else {
		fmt.Println("需加強")
	}
	// 注意: score 在 if 區塊外面不能使用

	// === 實際應用：模擬錯誤處理 ===
	// 這是 Go 最常見的模式！
	value, err := divide(10, 3)
	if err != nil {
		fmt.Printf("錯誤: %s\n", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", value)
	}

	// 除以零的情況
	if value, err := divide(10, 0); err != nil {
		fmt.Printf("錯誤: %s\n", err)
	} else {
		fmt.Printf("結果: %.2f\n", value)
	}

	// === switch 語句 ===
	fmt.Println("\n--- switch ---")

	// 基本 switch
	day := "Monday"
	switch day {
	case "Monday", "Tuesday", "Wednesday", "Thursday", "Friday":
		fmt.Println("工作日")
	case "Saturday", "Sunday":
		fmt.Println("週末")
	default:
		fmt.Println("未知")
	}

	// switch 不需要 break（自動 break）
	// 如果想要繼續執行下一個 case，用 fallthrough

	// switch 不帶條件（等同於 if/else if 鏈）
	price := 500
	switch {
	case price >= 1000:
		fmt.Println("高價商品")
	case price >= 500:
		fmt.Println("中價商品")
	case price >= 100:
		fmt.Println("低價商品")
	default:
		fmt.Println("特價商品")
	}

	// switch 帶初始化
	switch status := getOrderStatus(); status {
	case "pending":
		fmt.Println("訂單待處理")
	case "shipped":
		fmt.Println("訂單已出貨")
	case "completed":
		fmt.Println("訂單已完成")
	default:
		fmt.Printf("未知狀態: %s\n", status)
	}

	// ========== 練習題 ==========

	// 練習 1: 寫一個判斷成績等級的邏輯
	// 90+ = A, 80+ = B, 70+ = C, 60+ = D, 其他 = F
	grade := 78
	fmt.Printf("\n成績 %d 的等級是: ", grade)
	switch {
	case grade >= 90:
		fmt.Println("A")
	case grade >= 80:
		fmt.Println("B")
	case grade >= 70:
		fmt.Println("C")
	case grade >= 60:
		fmt.Println("D")
	default:
		fmt.Println("F")
	}

	// 練習 2: 判斷商品是否可以購買
	// 條件：已啟用(isEnabled=true) 且 庫存 > 0 且 價格 > 0
	isEnabled := true
	stock := 5
	productPrice := 100

	if isEnabled && stock > 0 && productPrice > 0 {
		fmt.Println("商品可以購買")
	} else {
		fmt.Println("商品無法購買")
	}

	// 練習 3: 實作一個簡單的折扣計算
	// 會員等級: "gold" 打 8 折, "silver" 打 9 折, 其他不打折
	memberLevel := "gold"
	originalPrice := 1000.0
	var finalPrice float64

	switch memberLevel {
	case "gold":
		finalPrice = originalPrice * 0.8
	case "silver":
		finalPrice = originalPrice * 0.9
	default:
		finalPrice = originalPrice
	}
	fmt.Printf("原價: %.0f, 會員等級: %s, 折扣後: %.0f\n",
		originalPrice, memberLevel, finalPrice)
}

// 模擬一個可能失敗的函式（回傳 value 和 error）
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("不能除以零")
	}
	return a / b, nil
}

func getOrderStatus() string {
	return "shipped"
}
