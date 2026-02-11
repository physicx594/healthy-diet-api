// ============================================
// Ex14: 測試 — Go 內建的測試框架
// ============================================
// 這個檔案包含要被測試的程式碼
// 測試檔在 ex14_testing_test.go
//
// 執行測試: go test -v -run Test ex14_testing.go ex14_testing_test.go
//
// 學習重點:
//   - Go 測試慣例
//   - 表格驅動測試 (Table-driven test)
//   - 子測試 (Subtests)
//   - 測試覆蓋率

package main

import (
	"fmt"
	"strings"
)

// === 要被測試的函式 ===

// Add 加法
func Add(a, b int) int {
	return a + b
}

// IsEven 判斷偶數
func IsEven(n int) bool {
	return n%2 == 0
}

// Abs 絕對值
func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// CalcDiscount 計算折扣
func CalcDiscount(price float64, discountPercent float64) (float64, error) {
	if price < 0 {
		return 0, fmt.Errorf("價格不能為負數: %f", price)
	}
	if discountPercent < 0 || discountPercent > 100 {
		return 0, fmt.Errorf("折扣百分比必須在 0-100 之間: %f", discountPercent)
	}
	return price * (1 - discountPercent/100), nil
}

// ValidateEmail 簡單的 email 驗證
func ValidateEmail(email string) bool {
	if len(email) < 5 {
		return false
	}
	if !strings.Contains(email, "@") {
		return false
	}
	parts := strings.Split(email, "@")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return false
	}
	if !strings.Contains(parts[1], ".") {
		return false
	}
	return true
}

// CalcPagination 計算分頁資訊
func CalcPagination(total, page, pageSize int) (totalPages, offset int) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page < 1 {
		page = 1
	}
	totalPages = (total + pageSize - 1) / pageSize
	offset = (page - 1) * pageSize
	return
}

func main() {
	fmt.Println("這個檔案的重點是測試！")
	fmt.Println("請執行: go test -v -run Test ex14_testing.go ex14_testing_test.go")
	fmt.Println("")
	fmt.Println("Go 測試慣例:")
	fmt.Println("  1. 測試檔名: xxx_test.go")
	fmt.Println("  2. 測試函式: func TestXxx(t *testing.T)")
	fmt.Println("  3. 放在同一個 package 裡")
	fmt.Println("  4. go test 自動找到並執行測試")
}
