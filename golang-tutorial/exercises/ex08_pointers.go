// ============================================
// Ex08: 指標 (Pointer)
// ============================================
// 執行方式: go run ex08_pointers.go
//
// 學習重點:
//   - 什麼是指標 & 和 *
//   - 為什麼需要指標
//   - 值傳遞 vs 指標傳遞
//   - nil 指標

package main

import "fmt"

func main() {
	// === 什麼是指標 ===
	// 指標存的是變數的「記憶體位址」
	x := 42
	p := &x // & 取得 x 的位址

	fmt.Printf("x 的值: %d\n", x)
	fmt.Printf("x 的位址: %p\n", &x)
	fmt.Printf("p 的值（位址）: %p\n", p)
	fmt.Printf("p 指向的值: %d\n", *p) // * 取得指標指向的值

	// 透過指標修改原始值
	*p = 100
	fmt.Printf("修改後 x = %d\n", x) // 100

	// === 為什麼需要指標 ===
	// Go 是「值傳遞」— 函式拿到的是副本

	fmt.Println("\n--- 值傳遞 vs 指標傳遞 ---")

	a := 10
	doubleByValue(a)
	fmt.Printf("值傳遞後: a = %d（沒變）\n", a)

	doubleByPointer(&a)
	fmt.Printf("指標傳遞後: a = %d（變了！）\n", a)

	// === Struct 與指標 ===
	fmt.Println("\n--- Struct 與指標 ---")

	// Product struct 定義在檔案底部（第 137 行）

	// 值傳遞：修改不會影響原始
	p1 := Product{Title: "沙拉", Price: 100}
	tryModify(p1)
	fmt.Printf("值傳遞: %+v（沒變）\n", p1)

	// 指標傳遞：會修改原始
	modifyByPointer(&p1)
	fmt.Printf("指標傳遞: %+v（價格變了）\n", p1)

	// === 什麼時候用指標 ===
	fmt.Println("\n--- 使用時機 ---")
	fmt.Println("1. 需要修改傳入的值")
	fmt.Println("2. Struct 很大，避免複製的開銷")
	fmt.Println("3. 表達「可能為空」的語意（nil pointer）")
	fmt.Println("4. 實作 interface 的方法（指標接收器）")

	// === nil 指標 ===
	fmt.Println("\n--- nil 指標 ---")
	var nilPtr *int
	fmt.Printf("nil 指標: %v\n", nilPtr)
	fmt.Printf("是否為 nil: %t\n", nilPtr == nil)

	// 存取 nil 指標會 panic！
	// fmt.Println(*nilPtr) // panic: runtime error

	// 安全的做法：先檢查 nil
	if nilPtr != nil {
		fmt.Println(*nilPtr)
	} else {
		fmt.Println("指標是 nil，不能存取")
	}

	// === new 函式 ===
	// new(T) 分配記憶體並回傳 *T（零值）
	np := new(int)
	fmt.Printf("\nnew(int): 值=%d, 位址=%p\n", *np, np)

	// === 實戰模式 ===
	fmt.Println("\n--- 實戰：選填欄位 ---")
	// 指標可以表達「欄位是否有設定」
	type UpdateProductRequest struct {
		Title *string `json:"title,omitempty"`
		Price *int    `json:"price,omitempty"`
	}

	// 只更新 price
	newPrice := 200
	req := UpdateProductRequest{
		Price: &newPrice, // Title 是 nil，表示不更新
	}

	if req.Title != nil {
		fmt.Printf("更新標題為: %s\n", *req.Title)
	} else {
		fmt.Println("標題不更新")
	}
	if req.Price != nil {
		fmt.Printf("更新價格為: %d\n", *req.Price)
	}

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 寫一個 swap 函式，用指標交換兩個整數
	m, n := 10, 20
	swap(&m, &n)
	fmt.Printf("swap 後: m=%d, n=%d\n", m, n) // m=20, n=10

	// 練習 2: 寫一個函式，安全地取得指標的值（如果是 nil 回傳預設值）
	var ptr1 *string
	str := "hello"
	ptr2 := &str
	fmt.Printf("nil 指標預設值: %q\n", safeDeref(ptr1, "default"))
	fmt.Printf("有值的指標: %q\n", safeDeref(ptr2, "default"))
}

// --- 函式 ---

func doubleByValue(n int) {
	n = n * 2 // 只修改副本
}

func doubleByPointer(n *int) {
	*n = *n * 2 // 修改原始值
}

type Product struct {
	Title string
	Price int
}

func tryModify(p Product) {
	p.Price = 999 // 只修改副本
}

func modifyByPointer(p *Product) {
	p.Price = 999 // 修改原始
}

// --- 練習題答案 ---

func swap(a, b *int) {
	*a, *b = *b, *a
}

func safeDeref(ptr *string, defaultVal string) string {
	if ptr == nil {
		return defaultVal
	}
	return *ptr
}
