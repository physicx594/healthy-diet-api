// ============================================
// Ex01: Hello World — 你的第一個 Go 程式
// ============================================
// 執行方式: go run ex01_hello_world.go
//
// 學習重點:
//   - package 與 import
//   - main 函式是程式進入點
//   - fmt.Println 基本輸出

package main

import "fmt"

func main() {
	// Go 程式從 main package 的 main() 開始執行
	fmt.Println("Hello, World!")
	fmt.Println("你好，Go 語言！")

	// ========== 練習題 ==========

	// 練習 1: 印出你的名字
	// fmt.Println("我的名字是 ???")

	// 練習 2: 使用 fmt.Printf 格式化輸出
	// 提示: fmt.Printf("我今年 %d 歲\n", 25)
	name := "David"
	age := 25
	fmt.Printf("我是 %s，今年 %d 歲\n", name, age)

	// 練習 3: 試試不同的格式化動詞
	// %s = 字串, %d = 整數, %f = 浮點數, %v = 任意型別, %T = 型別
	pi := 3.14159
	fmt.Printf("圓周率是 %f\n", pi)
	fmt.Printf("圓周率是 %.2f（取兩位小數）\n", pi)
	fmt.Printf("pi 的型別是 %T\n", pi)

	// 練習 4: 嘗試 fmt.Sprintf（回傳字串而非印出）
	message := fmt.Sprintf("%s 今年 %d 歲", name, age)
	fmt.Println(message)

	// 挑戰: 用 fmt.Printf 印出一個簡單的表格
	// 提示: 使用 \t (tab) 來對齊
	fmt.Println("\n--- 商品列表 ---")
	fmt.Printf("%-10s\t%s\t%s\n", "名稱", "價格", "數量")
	fmt.Printf("%-10s\t%d\t%d\n", "蘋果", 30, 5)
	fmt.Printf("%-10s\t%d\t%d\n", "香蕉", 20, 3)
}
