// ============================================
// Ex04: 迴圈 — Go 只有 for
// ============================================
// 執行方式: go run ex04_loops.go
//
// 學習重點:
//   - Go 只有 for，沒有 while / do-while
//   - for 的三種寫法
//   - range 遍歷
//   - break / continue

package main

import "fmt"

func main() {
	// === 經典 for 迴圈 ===
	fmt.Println("--- 經典 for ---")
	for i := 0; i < 5; i++ {
		fmt.Printf("i = %d\n", i)
	}

	// === 條件式 for（等同於 while）===
	fmt.Println("\n--- while 風格 ---")
	count := 0
	for count < 3 {
		fmt.Printf("count = %d\n", count)
		count++
	}

	// === 無限迴圈 ===
	// for {
	//     // 等同於 while(true)
	//     break // 用 break 跳出
	// }

	// === range 遍歷 slice ===
	fmt.Println("\n--- range slice ---")
	fruits := []string{"蘋果", "香蕉", "橘子", "葡萄"}

	// index 和 value 都要
	for i, fruit := range fruits {
		fmt.Printf("[%d] %s\n", i, fruit)
	}

	// 只要 value（用 _ 忽略 index）
	fmt.Println("\n只要 value:")
	for _, fruit := range fruits {
		fmt.Println(fruit)
	}

	// 只要 index
	fmt.Println("\n只要 index:")
	for i := range fruits {
		fmt.Printf("index: %d\n", i)
	}

	// === range 遍歷 map ===
	fmt.Println("\n--- range map ---")
	prices := map[string]int{
		"蘋果": 30,
		"香蕉": 20,
		"橘子": 25,
	}
	for name, price := range prices {
		fmt.Printf("%s: $%d\n", name, price)
	}

	// === range 遍歷字串 ===
	fmt.Println("\n--- range string ---")
	for i, ch := range "Hello你好" {
		fmt.Printf("index=%d, char=%c, unicode=%d\n", i, ch, ch)
	}

	// === break 與 continue ===
	fmt.Println("\n--- break & continue ---")

	// continue: 跳過偶數
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue
		}
		fmt.Printf("%d ", i) // 1 3 5 7 9
	}
	fmt.Println()

	// break: 找到目標就停止
	target := "橘子"
	for i, fruit := range fruits {
		if fruit == target {
			fmt.Printf("找到 %s 在位置 %d\n", target, i)
			break
		}
	}

	// === 標籤 break（跳出巢狀迴圈）===
	fmt.Println("\n--- 標籤 break ---")
outer:
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if i == 1 && j == 1 {
				fmt.Println("在 (1,1) 跳出所有迴圈")
				break outer
			}
			fmt.Printf("(%d, %d) ", i, j)
		}
		fmt.Println()
	}

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 計算 1 到 100 的總和
	sum := 0
	for i := 1; i <= 100; i++ {
		sum += i
	}
	fmt.Printf("1+2+...+100 = %d\n", sum)

	// 練習 2: 用 for + range 找出 slice 中的最大值
	numbers := []int{34, 78, 12, 95, 43, 67}
	max := numbers[0]
	for _, n := range numbers {
		if n > max {
			max = n
		}
	}
	fmt.Printf("最大值: %d\n", max)

	// 練習 3: 印出九九乘法表（1~9）
	fmt.Println("\n--- 九九乘法表 ---")
	for i := 1; i <= 9; i++ {
		for j := 1; j <= 9; j++ {
			fmt.Printf("%d×%d=%-4d", i, j, i*j)
		}
		fmt.Println()
	}

	// 挑戰: 模擬分頁查詢
	// 有 23 筆商品，每頁 10 筆，印出每頁包含的商品範圍
	totalItems := 23
	pageSize := 10
	fmt.Println("\n--- 分頁模擬 ---")
	for page := 1; ; page++ {
		start := (page-1)*pageSize + 1
		end := page * pageSize
		if end > totalItems {
			end = totalItems
		}
		fmt.Printf("第 %d 頁: 商品 %d ~ %d\n", page, start, end)
		if end >= totalItems {
			break
		}
	}
}
