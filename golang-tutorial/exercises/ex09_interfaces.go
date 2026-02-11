// ============================================
// Ex09: Interface — Go 的多型
// ============================================
// 執行方式: go run ex09_interfaces.go
//
// 學習重點:
//   - Interface 定義與實作（隱式實作）
//   - 空 interface (any)
//   - 型別斷言 (type assertion)
//   - 型別 switch
//   - 常見的標準庫 interface

package main

import (
	"fmt"
	"math"
)

// === 定義 Interface ===
// Interface 是一組方法的集合
// 任何 struct 只要實作了這些方法，就自動滿足這個 interface
// 不需要像 Java 那樣明確寫 implements！

type Shape interface {
	Area() float64
	Perimeter() float64
}

// === 實作 Interface ===

// Circle
type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Rectangle
type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// === 使用 Interface ===
func printShapeInfo(s Shape) {
	fmt.Printf("  面積: %.2f, 周長: %.2f\n", s.Area(), s.Perimeter())
}

// === 實戰範例：折扣策略 ===

type DiscountStrategy interface {
	Calculate(price float64) float64
	Name() string
}

// 百分比折扣
type PercentDiscount struct {
	Percent float64
}

func (d PercentDiscount) Calculate(price float64) float64 {
	return price * (1 - d.Percent/100)
}

func (d PercentDiscount) Name() string {
	return fmt.Sprintf("%.0f%% 折扣", d.Percent)
}

// 固定金額折扣
type FixedDiscount struct {
	Amount float64
}

func (d FixedDiscount) Calculate(price float64) float64 {
	result := price - d.Amount
	if result < 0 {
		return 0
	}
	return result
}

func (d FixedDiscount) Name() string {
	return fmt.Sprintf("折 $%.0f", d.Amount)
}

// 滿額折扣
type ThresholdDiscount struct {
	Threshold float64
	Discount  float64
}

func (d ThresholdDiscount) Calculate(price float64) float64 {
	if price >= d.Threshold {
		return price - d.Discount
	}
	return price
}

func (d ThresholdDiscount) Name() string {
	return fmt.Sprintf("滿 $%.0f 折 $%.0f", d.Threshold, d.Discount)
}

func applyDiscount(price float64, strategy DiscountStrategy) float64 {
	return strategy.Calculate(price)
}

// === Stringer Interface ===
// fmt 套件的 Stringer interface
// type Stringer interface {
//     String() string
// }

type Product struct {
	Title string
	Price int
}

// 實作 Stringer，讓 fmt.Println 自動使用
func (p Product) String() string {
	return fmt.Sprintf("[%s] $%d", p.Title, p.Price)
}

func main() {
	// === 基本 Interface 使用 ===
	fmt.Println("--- Shape Interface ---")

	shapes := []Shape{
		Circle{Radius: 5},
		Rectangle{Width: 4, Height: 6},
		Circle{Radius: 3},
	}

	for _, s := range shapes {
		fmt.Printf("%T:\n", s)
		printShapeInfo(s)
	}

	// === 空 interface (any) ===
	fmt.Println("\n--- 空 interface ---")
	// any 可以接受任何型別的值（Go 1.18 後 any 等同於 interface{}）
	var anything any
	anything = 42
	fmt.Printf("值: %v, 型別: %T\n", anything, anything)
	anything = "hello"
	fmt.Printf("值: %v, 型別: %T\n", anything, anything)
	anything = []int{1, 2, 3}
	fmt.Printf("值: %v, 型別: %T\n", anything, anything)

	// === 型別斷言 (Type Assertion) ===
	fmt.Println("\n--- 型別斷言 ---")
	var s Shape = Circle{Radius: 5}

	// 安全的型別斷言（用兩個回傳值）
	if circle, ok := s.(Circle); ok {
		fmt.Printf("是 Circle，半徑: %.0f\n", circle.Radius)
	}

	if _, ok := s.(Rectangle); !ok {
		fmt.Println("不是 Rectangle")
	}

	// === 型別 Switch ===
	fmt.Println("\n--- 型別 switch ---")
	checkType(42)
	checkType("hello")
	checkType(3.14)
	checkType(true)
	checkType([]int{1, 2, 3})

	// === 折扣策略實戰 ===
	fmt.Println("\n--- 折扣策略 ---")
	originalPrice := 1000.0

	strategies := []DiscountStrategy{
		PercentDiscount{Percent: 20},
		FixedDiscount{Amount: 150},
		ThresholdDiscount{Threshold: 800, Discount: 100},
	}

	for _, strategy := range strategies {
		finalPrice := applyDiscount(originalPrice, strategy)
		fmt.Printf("  %s: $%.0f → $%.0f\n", strategy.Name(), originalPrice, finalPrice)
	}

	// === Stringer ===
	fmt.Println("\n--- Stringer ---")
	p := Product{Title: "有機沙拉", Price: 120}
	fmt.Println(p) // 自動呼叫 String() 方法

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 定義一個 PaymentMethod interface
	//         實作 CreditCard 和 Cash 兩種支付方式
	cc := CreditCard{CardNumber: "****-1234", Fee: 0.02}
	cash := Cash{}

	processPayment(500, cc)
	processPayment(500, cash)
}

// --- 型別 switch ---

func checkType(v any) {
	switch val := v.(type) {
	case int:
		fmt.Printf("  整數: %d\n", val)
	case string:
		fmt.Printf("  字串: %q\n", val)
	case float64:
		fmt.Printf("  浮點數: %f\n", val)
	case bool:
		fmt.Printf("  布林: %t\n", val)
	default:
		fmt.Printf("  未知型別: %T = %v\n", val, val)
	}
}

// --- 練習題答案 ---

type PaymentMethod interface {
	Pay(amount float64) string
	MethodName() string
}

type CreditCard struct {
	CardNumber string
	Fee        float64 // 手續費比例
}

func (c CreditCard) Pay(amount float64) string {
	total := amount * (1 + c.Fee)
	return fmt.Sprintf("信用卡 %s 付款 $%.0f（含手續費 $%.0f）",
		c.CardNumber, total, amount*c.Fee)
}

func (c CreditCard) MethodName() string {
	return "信用卡"
}

type Cash struct{}

func (c Cash) Pay(amount float64) string {
	return fmt.Sprintf("現金付款 $%.0f", amount)
}

func (c Cash) MethodName() string {
	return "現金"
}

func processPayment(amount float64, method PaymentMethod) {
	fmt.Printf("[%s] %s\n", method.MethodName(), method.Pay(amount))
}
