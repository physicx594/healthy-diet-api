// ============================================
// Ex11: Goroutine 與 Channel — Go 的並行處理
// ============================================
// 執行方式: go run ex11_goroutines.go
//
// 學習重點:
//   - goroutine 基礎
//   - channel 通訊
//   - 緩衝 channel
//   - select 語句
//   - sync.WaitGroup
//   - sync.Mutex

package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	// === Goroutine 基礎 ===
	// goroutine 是 Go 的輕量級執行緒（可以同時跑數十萬個）
	fmt.Println("--- Goroutine 基礎 ---")

	// 用 go 關鍵字啟動 goroutine
	go sayHello("Alice")
	go sayHello("Bob")
	go sayHello("Charlie")

	// 主程式需要等待，否則 goroutine 還沒跑完就結束了
	time.Sleep(100 * time.Millisecond)

	// === WaitGroup: 等待多個 goroutine 完成 ===
	fmt.Println("\n--- WaitGroup ---")
	var wg sync.WaitGroup

	for i := 1; i <= 5; i++ {
		wg.Add(1) // 計數器 +1
		go func(id int) {
			defer wg.Done() // 完成時計數器 -1
			fmt.Printf("Worker %d 開始工作\n", id)
			time.Sleep(50 * time.Millisecond)
			fmt.Printf("Worker %d 完成\n", id)
		}(i)
	}

	wg.Wait() // 等待所有 goroutine 完成
	fmt.Println("所有 Worker 完成！")

	// === Channel 基礎 ===
	// channel 是 goroutine 之間溝通的管道
	fmt.Println("\n--- Channel ---")

	// 建立 channel
	ch := make(chan string)

	// 在 goroutine 中發送訊息
	go func() {
		ch <- "Hello from goroutine!" // 發送
	}()

	// 在主程式接收
	msg := <-ch // 接收（會阻塞直到有訊息）
	fmt.Println(msg)

	// === Channel 傳遞資料 ===
	fmt.Println("\n--- Channel 傳遞資料 ---")
	numbers := make(chan int)

	// 生產者
	go func() {
		for i := 1; i <= 5; i++ {
			numbers <- i
		}
		close(numbers) // 關閉 channel（重要！）
	}()

	// 消費者（用 range 接收直到 channel 關閉）
	for n := range numbers {
		fmt.Printf("收到: %d\n", n)
	}

	// === 緩衝 Channel ===
	fmt.Println("\n--- 緩衝 Channel ---")
	// 無緩衝: 發送和接收必須同時準備好
	// 有緩衝: 可以先放入 N 個值而不阻塞
	buffered := make(chan int, 3) // 緩衝大小為 3

	buffered <- 1
	buffered <- 2
	buffered <- 3
	// buffered <- 4 // 這會阻塞！因為緩衝已滿

	fmt.Println(<-buffered) // 1
	fmt.Println(<-buffered) // 2
	fmt.Println(<-buffered) // 3

	// === Select: 多 Channel 監聽 ===
	fmt.Println("\n--- Select ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(30 * time.Millisecond)
		ch1 <- "來自 channel 1"
	}()
	go func() {
		time.Sleep(20 * time.Millisecond)
		ch2 <- "來自 channel 2"
	}()

	// select 會等待第一個就緒的 channel
	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println(msg1)
		case msg2 := <-ch2:
			fmt.Println(msg2)
		}
	}

	// === Select + Timeout ===
	fmt.Println("\n--- Select Timeout ---")
	slowCh := make(chan string)
	go func() {
		time.Sleep(200 * time.Millisecond)
		slowCh <- "慢慢來的結果"
	}()

	select {
	case result := <-slowCh:
		fmt.Println(result)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("超時了！")
	}

	// === Mutex: 保護共享資源 ===
	fmt.Println("\n--- Mutex ---")
	counter := &SafeCounter{}

	var wg2 sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg2.Add(1)
		go func() {
			defer wg2.Done()
			counter.Increment()
		}()
	}
	wg2.Wait()
	fmt.Printf("計數器（安全）: %d\n", counter.Value())

	// === 實戰模式：並行 API 呼叫 ===
	fmt.Println("\n--- 實戰：並行 API 呼叫 ---")
	results := fetchAllProducts()
	for _, r := range results {
		fmt.Printf("  %s\n", r)
	}

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習: 用 goroutine + channel 計算多個數字的平方和
	nums := []int{1, 2, 3, 4, 5}
	total := parallelSquareSum(nums)
	fmt.Printf("1² + 2² + 3² + 4² + 5² = %d\n", total) // 55
}

// --- 函式 ---

func sayHello(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

// 安全的計數器（使用 Mutex）
type SafeCounter struct {
	mu    sync.Mutex
	count int
}

func (c *SafeCounter) Increment() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.count++
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

// 模擬並行 API 呼叫
func fetchAllProducts() []string {
	apis := []string{"商品API", "價格API", "庫存API"}
	results := make(chan string, len(apis))

	for _, api := range apis {
		go func(name string) {
			// 模擬 API 呼叫
			time.Sleep(30 * time.Millisecond)
			results <- fmt.Sprintf("%s: 回應成功", name)
		}(api)
	}

	var output []string
	for range apis {
		output = append(output, <-results)
	}
	return output
}

// --- 練習題答案 ---

func parallelSquareSum(nums []int) int {
	ch := make(chan int, len(nums))

	for _, n := range nums {
		go func(val int) {
			ch <- val * val
		}(n)
	}

	total := 0
	for range nums {
		total += <-ch
	}
	return total
}
