// ============================================
// Ex07: Slice 與 Map
// ============================================
// 執行方式: go run ex07_slices_maps.go
//
// 學習重點:
//   - Array vs Slice
//   - Slice 操作: append, copy, 切片
//   - Map 操作: 新增、刪除、查找
//   - nil slice vs 空 slice

package main

import (
	"fmt"
	"sort"
)

func main() {
	// === Array（陣列）===
	// 固定長度，很少直接使用
	fmt.Println("--- Array ---")
	var arr [3]int = [3]int{1, 2, 3}
	fmt.Println(arr)
	fmt.Printf("長度: %d\n", len(arr))

	// === Slice（切片）===
	// 動態長度，Go 中最常用的集合
	fmt.Println("\n--- Slice ---")

	// 建立 slice
	s1 := []int{1, 2, 3, 4, 5}           // 字面值
	s2 := make([]int, 5)                  // make: 長度 5，值全為 0
	s3 := make([]int, 0, 10)              // make: 長度 0，容量 10
	fmt.Printf("s1=%v, len=%d, cap=%d\n", s1, len(s1), cap(s1))
	fmt.Printf("s2=%v, len=%d, cap=%d\n", s2, len(s2), cap(s2))
	fmt.Printf("s3=%v, len=%d, cap=%d\n", s3, len(s3), cap(s3))

	// append: 新增元素
	s3 = append(s3, 10, 20, 30)
	fmt.Printf("append 後: %v, len=%d\n", s3, len(s3))

	// 切片操作 [start:end]（不含 end）
	fmt.Println("\n--- 切片 ---")
	nums := []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}
	fmt.Printf("nums[2:5] = %v\n", nums[2:5])   // [2 3 4]
	fmt.Printf("nums[:3]  = %v\n", nums[:3])     // [0 1 2]
	fmt.Printf("nums[7:]  = %v\n", nums[7:])     // [7 8 9]
	fmt.Printf("nums[:]   = %v\n", nums[:])      // 全部

	// nil slice vs 空 slice
	fmt.Println("\n--- nil vs 空 slice ---")
	var nilSlice []int         // nil slice
	emptySlice := []int{}      // 空 slice
	fmt.Printf("nil slice: %v, len=%d, 是否為 nil: %t\n", nilSlice, len(nilSlice), nilSlice == nil)
	fmt.Printf("空 slice:  %v, len=%d, 是否為 nil: %t\n", emptySlice, len(emptySlice), emptySlice == nil)
	// 重要：兩者在 JSON 序列化時不同！
	// nil slice → null, 空 slice → []

	// 常見的 slice 操作
	fmt.Println("\n--- 常見操作 ---")

	// 刪除元素（刪除 index 2）
	original := []string{"a", "b", "c", "d", "e"}
	index := 2
	result := append(original[:index], original[index+1:]...)
	fmt.Printf("刪除 index %d: %v\n", index, result)

	// 排序
	unsorted := []int{5, 3, 8, 1, 9, 2}
	sort.Ints(unsorted)
	fmt.Printf("排序後: %v\n", unsorted)

	// 字串排序
	names := []string{"Charlie", "Alice", "Bob"}
	sort.Strings(names)
	fmt.Printf("字串排序: %v\n", names)

	// 反轉
	reversed := []int{1, 2, 3, 4, 5}
	for i, j := 0, len(reversed)-1; i < j; i, j = i+1, j-1 {
		reversed[i], reversed[j] = reversed[j], reversed[i]
	}
	fmt.Printf("反轉: %v\n", reversed)

	// === Map ===
	fmt.Println("\n--- Map ---")

	// 建立 map
	prices := map[string]int{
		"蘋果": 30,
		"香蕉": 20,
		"葡萄": 50,
	}
	fmt.Println(prices)

	// 新增/修改
	prices["橘子"] = 25
	prices["蘋果"] = 35 // 覆蓋

	// 刪除
	delete(prices, "香蕉")
	fmt.Printf("刪除香蕉後: %v\n", prices)

	// 查找（重要！要用兩個回傳值）
	if price, ok := prices["蘋果"]; ok {
		fmt.Printf("蘋果的價格: $%d\n", price)
	} else {
		fmt.Println("找不到蘋果")
	}

	if _, ok := prices["芒果"]; !ok {
		fmt.Println("沒有芒果")
	}

	// 遍歷 map
	fmt.Println("\n遍歷 map:")
	for name, price := range prices {
		fmt.Printf("  %s: $%d\n", name, price)
	}

	// map 長度
	fmt.Printf("共 %d 種水果\n", len(prices))

	// === 實戰模式：商品分類 ===
	fmt.Println("\n--- 實戰：商品分類 ---")
	products := []struct {
		Name     string
		Category string
		Price    int
	}{
		{"有機沙拉", "蔬菜", 120},
		{"雞胸肉", "蛋白質", 200},
		{"糙米飯", "碳水", 80},
		{"花椰菜", "蔬菜", 60},
		{"鮭魚", "蛋白質", 350},
	}

	// 用 map 分組
	grouped := make(map[string][]string)
	for _, p := range products {
		grouped[p.Category] = append(grouped[p.Category], p.Name)
	}
	for category, items := range grouped {
		fmt.Printf("%s: %v\n", category, items)
	}

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 去除 slice 中的重複元素
	duplicates := []int{1, 2, 3, 2, 4, 3, 5, 1}
	unique := removeDuplicates(duplicates)
	fmt.Printf("去重: %v → %v\n", duplicates, unique)

	// 練習 2: 統計字串中每個字元出現的次數
	text := "hello world"
	charCount := countChars(text)
	fmt.Printf("字元統計: %v\n", charCount)

	// 練習 3: 合併兩個 map
	m1 := map[string]int{"a": 1, "b": 2}
	m2 := map[string]int{"b": 3, "c": 4}
	merged := mergeMaps(m1, m2)
	fmt.Printf("合併: %v\n", merged) // m2 覆蓋 m1
}

// --- 練習題答案 ---

func removeDuplicates(nums []int) []int {
	seen := make(map[int]bool)
	var result []int
	for _, n := range nums {
		if !seen[n] {
			seen[n] = true
			result = append(result, n)
		}
	}
	return result
}

func countChars(s string) map[rune]int {
	counts := make(map[rune]int)
	for _, ch := range s {
		counts[ch]++
	}
	return counts
}

func mergeMaps(m1, m2 map[string]int) map[string]int {
	result := make(map[string]int)
	for k, v := range m1 {
		result[k] = v
	}
	for k, v := range m2 {
		result[k] = v // m2 覆蓋 m1
	}
	return result
}
