// ============================================
// Ex05: 函式
// ============================================
// 執行方式: go run ex05_functions.go
//
// 學習重點:
//   - 函式宣告與呼叫
//   - 多回傳值（Go 的特色）
//   - 命名回傳值
//   - 可變參數 (variadic)
//   - 函式作為值 / 匿名函式
//   - defer

package main

import (
	"fmt"
	"strings"
)

func main() {
	// === 基本函式呼叫 ===
	greet("David")
	result := add(3, 5)
	fmt.Printf("3 + 5 = %d\n", result)

	// === 多回傳值 ===
	// 這是 Go 最重要的模式之一：回傳 (結果, 錯誤)
	quotient, err := safeDivide(10, 3)
	if err != nil {
		fmt.Printf("錯誤: %s\n", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", quotient)
	}

	// 用 _ 忽略不需要的回傳值
	_, err = safeDivide(10, 0)
	if err != nil {
		fmt.Printf("預期的錯誤: %s\n", err)
	}

	// === 命名回傳值 ===
	area, perimeter := rectangle(5, 3)
	fmt.Printf("長方形: 面積=%f, 周長=%f\n", area, perimeter)

	// === 可變參數 ===
	fmt.Println("\n--- 可變參數 ---")
	fmt.Printf("sum() = %d\n", sum())
	fmt.Printf("sum(1) = %d\n", sum(1))
	fmt.Printf("sum(1,2,3,4,5) = %d\n", sum(1, 2, 3, 4, 5))

	// 用 ... 展開 slice 傳入可變參數
	nums := []int{10, 20, 30}
	fmt.Printf("sum(10,20,30) = %d\n", sum(nums...))

	// === 函式作為值 ===
	fmt.Println("\n--- 函式作為值 ---")
	operation := add // 把函式賦值給變數
	fmt.Printf("operation(3, 5) = %d\n", operation(3, 5))

	// 匿名函式
	double := func(n int) int {
		return n * 2
	}
	fmt.Printf("double(7) = %d\n", double(7))

	// 立即執行匿名函式
	result2 := func(a, b int) int {
		return a * b
	}(6, 7)
	fmt.Printf("6 * 7 = %d\n", result2)

	// === 高階函式：函式作為參數 ===
	fmt.Println("\n--- 高階函式 ---")
	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	evens := filter(numbers, func(n int) bool {
		return n%2 == 0
	})
	fmt.Printf("偶數: %v\n", evens)

	greaterThan5 := filter(numbers, func(n int) bool {
		return n > 5
	})
	fmt.Printf("大於5: %v\n", greaterThan5)

	// === defer ===
	// defer 會在函式結束前執行（LIFO 順序）
	fmt.Println("\n--- defer ---")
	deferDemo()

	// === 閉包 (Closure) ===
	fmt.Println("\n--- 閉包 ---")
	counter := makeCounter()
	fmt.Println(counter()) // 1
	fmt.Println(counter()) // 2
	fmt.Println(counter()) // 3

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 寫一個計算折扣價的函式
	fmt.Printf("原價 1000, 金卡折扣: %.0f\n", applyDiscount(1000, "gold"))
	fmt.Printf("原價 1000, 銀卡折扣: %.0f\n", applyDiscount(1000, "silver"))
	fmt.Printf("原價 1000, 一般折扣: %.0f\n", applyDiscount(1000, "normal"))

	// 練習 2: 寫一個字串處理函式
	fmt.Println(formatProductName("  organic SALAD  "))

	// 練習 3: 使用 map + filter 模式
	prices := []int{50, 120, 300, 80, 500, 45}
	expensive := filter(prices, func(p int) bool { return p >= 100 })
	fmt.Printf("價格 >= 100 的商品: %v\n", expensive)
}

// --- 函式定義 ---

// 基本函式：沒有回傳值
func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// 有回傳值
func add(a, b int) int {
	return a + b
}

// 多回傳值（Go 的經典模式）
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除數不能為零")
	}
	return a / b, nil
}

// 命名回傳值
func rectangle(width, height float64) (area, perimeter float64) {
	area = width * height
	perimeter = 2 * (width + height)
	return // 裸 return，自動回傳命名的回傳值
}

// 可變參數 (variadic)
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// 高階函式：接受函式作為參數
func filter(nums []int, fn func(int) bool) []int {
	var result []int
	for _, n := range nums {
		if fn(n) {
			result = append(result, n)
		}
	}
	return result
}

// defer 範例
func deferDemo() {
	fmt.Println("開始")
	defer fmt.Println("defer 1（最後執行）")
	defer fmt.Println("defer 2（倒數第二）")
	fmt.Println("結束")
	// 輸出順序: 開始 → 結束 → defer 2 → defer 1
}

// 閉包範例
func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

// 練習題的答案函式

func applyDiscount(price float64, level string) float64 {
	switch level {
	case "gold":
		return price * 0.8
	case "silver":
		return price * 0.9
	default:
		return price
	}
}

func formatProductName(name string) string {
	trimmed := strings.TrimSpace(name)
	return strings.Title(strings.ToLower(trimmed))
}
