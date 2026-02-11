# Go 新手速查手冊 (手機版)

> 通勤、等人、睡前都能看的 Go 語言教學
> 每個章節 2-3 分鐘就能讀完

---

## 目錄

1. [Hello World](#1-hello-world)
2. [變數與型別](#2-變數與型別)
3. [條件判斷](#3-條件判斷)
4. [迴圈](#4-迴圈)
5. [函式](#5-函式)
6. [Struct](#6-struct)
7. [Slice](#7-slice)
8. [Map](#8-map)
9. [指標](#9-指標)
10. [Interface](#10-interface)
11. [錯誤處理](#11-錯誤處理)
12. [Goroutine](#12-goroutine)
13. [Channel](#13-channel)
14. [JSON 處理](#14-json-處理)
15. [測試](#15-測試)
16. [常用標準庫](#16-常用標準庫)
17. [Gin 框架速查](#17-gin-框架速查)
18. [Go 常見慣例](#18-go-常見慣例)

---

## 1. Hello World

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

**重點：**
- 每個 Go 檔案都屬於一個 `package`
- 程式從 `main` package 的 `main()` 開始
- `fmt` 是格式化輸出的標準庫

---

## 2. 變數與型別

```go
// 三種宣告方式
var name string = "David"  // 完整
var age = 25               // 自動推斷
city := "Taipei"           // 短宣告（最常用）

// 基本型別
var (
    i int     = 42      // 整數
    f float64 = 3.14    // 浮點數
    s string  = "hello" // 字串
    b bool    = true    // 布林
)

// 零值（未賦值的預設值）
// int → 0
// float64 → 0.0
// string → ""
// bool → false

// 常數
const PageSize = 10

// iota（自動遞增）
const (
    Pending  = iota  // 0
    Active           // 1
    Disabled         // 2
)
```

**重點：**
- `:=` 只能在函式內用
- Go 不會自動轉型，要明確寫 `int(x)`
- 零值很重要，不會有 undefined

---

## 3. 條件判斷

```go
// if / else
if age >= 18 {
    fmt.Println("成年")
} else {
    fmt.Println("未成年")
}

// if 帶初始化（Go 特色！）
if err := doSomething(); err != nil {
    fmt.Println("錯誤:", err)
}

// switch（不需要 break）
switch day {
case "Mon", "Tue", "Wed":
    fmt.Println("工作日")
default:
    fmt.Println("其他")
}

// switch 不帶條件
switch {
case score >= 90:
    fmt.Println("A")
case score >= 80:
    fmt.Println("B")
}
```

**重點：**
- 不需要括號 `()`，但大括號 `{}` 必須
- `if err != nil` 是 Go 最常見的模式
- switch 自動 break

---

## 4. 迴圈

```go
// Go 只有 for，沒有 while

// 經典 for
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// while 風格
for count < 10 {
    count++
}

// 無限迴圈
for {
    break // 用 break 跳出
}

// range 遍歷 slice
for i, v := range items {
    fmt.Println(i, v)
}

// 只要 value
for _, v := range items {
    fmt.Println(v)
}

// range 遍歷 map
for key, val := range myMap {
    fmt.Println(key, val)
}
```

**重點：**
- `_` 用來忽略不需要的值
- `range` 是遍歷的萬用工具
- `break` / `continue` 跟其他語言一樣

---

## 5. 函式

```go
// 基本函式
func add(a, b int) int {
    return a + b
}

// 多回傳值（Go 的核心！）
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("除以零")
    }
    return a / b, nil
}

// 使用多回傳值
result, err := divide(10, 3)
if err != nil {
    log.Fatal(err)
}

// 可變參數
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
sum(1, 2, 3, 4, 5)

// defer: 函式結束前執行
func readFile() {
    f, _ := os.Open("file.txt")
    defer f.Close() // 保證會關閉
    // 讀取檔案...
}
```

**重點：**
- 多回傳值是 Go 的招牌功能
- `(結果, error)` 是標準模式
- `defer` 常用於資源清理

---

## 6. Struct

```go
// 定義
type Product struct {
    ID    int    `json:"id"`
    Title string `json:"title"`
    Price int    `json:"price"`
}

// 建立
p := Product{
    Title: "沙拉",
    Price: 120,
}

// 方法（值接收器）
func (p Product) Display() string {
    return fmt.Sprintf("%s: $%d", p.Title, p.Price)
}

// 方法（指標接收器 → 會修改原始值）
func (p *Product) SetPrice(price int) {
    p.Price = price
}

// 嵌入（類似繼承）
type Order struct {
    Product  // 匿名嵌入
    Quantity int
}
```

**重點：**
- 大寫開頭 = 公開，小寫 = 私有
- `json:"xxx"` 控制 JSON 欄位名
- 指標接收器用 `*`，會修改原始值

---

## 7. Slice

```go
// 建立
s := []int{1, 2, 3}
s := make([]int, 0, 10) // 長度 0，容量 10

// 新增
s = append(s, 4, 5)

// 切片
s[1:3]  // [2, 3]
s[:2]   // [1, 2]
s[2:]   // [3, 4, 5]

// 遍歷
for i, v := range s {
    fmt.Println(i, v)
}

// 長度與容量
len(s)  // 目前元素數
cap(s)  // 底層陣列大小

// ⚠️ nil vs 空 slice
var a []int    // nil → JSON 變成 null
b := []int{}   // 空 → JSON 變成 []
// API 回傳永遠用空 slice！
```

**重點：**
- `append` 會回傳新的 slice
- API 回傳要用 `[]int{}` 不要用 `nil`
- `make` 可以預分配容量提升效能

---

## 8. Map

```go
// 建立
m := map[string]int{
    "apple":  30,
    "banana": 20,
}
m := make(map[string]int)

// 新增/修改
m["orange"] = 25

// 刪除
delete(m, "apple")

// 查找（重要！）
price, ok := m["apple"]
if ok {
    fmt.Println("找到:", price)
} else {
    fmt.Println("沒找到")
}

// 遍歷（順序不固定）
for k, v := range m {
    fmt.Println(k, v)
}
```

**重點：**
- 查找時一定要用 `val, ok` 兩個回傳值
- Map 遍歷順序是隨機的
- Map 的零值是 `nil`，要先 `make`

---

## 9. 指標

```go
x := 42
p := &x   // & 取位址
fmt.Println(*p)  // * 取值 → 42

*p = 100   // 透過指標修改
fmt.Println(x)  // 100

// 為什麼需要指標？
// Go 是值傳遞，函式拿到的是副本

func double(n int) {
    n = n * 2  // 只改副本，沒用！
}

func doublePtr(n *int) {
    *n = *n * 2  // 改原始值！
}

// 指標 = nil 表示「沒有值」
var p *int  // nil
if p != nil {
    fmt.Println(*p)
}
```

**重點：**
- `&` 取位址，`*` 取值
- 函式要修改參數就傳指標
- Struct 大就傳指標（避免複製）

---

## 10. Interface

```go
// 定義
type Shape interface {
    Area() float64
}

// 實作（隱式！不需要寫 implements）
type Circle struct{ Radius float64 }

func (c Circle) Area() float64 {
    return 3.14 * c.Radius * c.Radius
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 {
    return r.W * r.H
}

// 使用
func printArea(s Shape) {
    fmt.Println(s.Area())
}
printArea(Circle{5})
printArea(Rect{3, 4})

// 空 interface（接受任何型別）
var x any  // any = interface{}
x = 42
x = "hello"

// 型別斷言
if s, ok := x.(string); ok {
    fmt.Println("是字串:", s)
}
```

**重點：**
- 只要實作了方法就自動滿足 interface
- `any` 等於 `interface{}`
- 型別斷言要用 `val, ok` 模式

---

## 11. 錯誤處理

```go
// error 是一個 interface
// type error interface { Error() string }

// 建立錯誤
err := errors.New("something wrong")
err := fmt.Errorf("找不到 ID: %s", id)

// 最經典的模式
result, err := doSomething()
if err != nil {
    return fmt.Errorf("操作失敗: %w", err)
}

// 哨兵錯誤
var ErrNotFound = errors.New("not found")

// 檢查錯誤鏈
if errors.Is(err, ErrNotFound) {
    // 處理 404
}

// 自定義錯誤
type APIError struct {
    Code    int
    Message string
}
func (e *APIError) Error() string {
    return e.Message
}
```

**重點：**
- `if err != nil` 你會寫一萬次
- `%w` 包裝錯誤保留錯誤鏈
- `errors.Is` / `errors.As` 檢查錯誤

---

## 12. Goroutine

```go
// 啟動 goroutine
go doSomething()

// 匿名函式
go func() {
    fmt.Println("在另一個 goroutine")
}()

// WaitGroup: 等待所有完成
var wg sync.WaitGroup
for i := 0; i < 5; i++ {
    wg.Add(1)
    go func(id int) {
        defer wg.Done()
        fmt.Println("Worker", id)
    }(i)
}
wg.Wait()

// Mutex: 保護共享資源
var mu sync.Mutex
mu.Lock()
count++
mu.Unlock()
```

**重點：**
- `go` 關鍵字就能啟動並行
- 極輕量，可以開數十萬個
- 一定要用 WaitGroup 或 Channel 等待

---

## 13. Channel

```go
// 建立
ch := make(chan int)        // 無緩衝
ch := make(chan int, 10)    // 緩衝 10

// 發送與接收
ch <- 42       // 發送
val := <-ch    // 接收

// 關閉 + range
close(ch)
for v := range ch {
    fmt.Println(v)
}

// select: 多 channel 監聽
select {
case msg := <-ch1:
    fmt.Println(msg)
case msg := <-ch2:
    fmt.Println(msg)
case <-time.After(3 * time.Second):
    fmt.Println("超時")
}
```

**重點：**
- 無緩衝 channel 會阻塞到對方準備好
- 用完要 `close`，消費者才知道結束
- `select` 處理多個 channel

---

## 14. JSON 處理

```go
type Product struct {
    ID    int    `json:"id"`
    Title string `json:"title"`
    Price int    `json:"price,omitempty"`
}

// struct → JSON
data, _ := json.Marshal(product)

// JSON → struct
var p Product
json.Unmarshal([]byte(jsonStr), &p)

// JSON → map（不知道結構時）
var m map[string]any
json.Unmarshal(data, &m)
```

**常用 JSON tag：**
| Tag | 效果 |
|-----|------|
| `json:"name"` | JSON 欄位名 |
| `json:"-"` | 不輸出到 JSON |
| `json:",omitempty"` | 零值時省略 |
| `json:",string"` | 數字用字串表示 |

---

## 15. 測試

```go
// 檔案: math_test.go
package math

import "testing"

// 基本測試
func TestAdd(t *testing.T) {
    if Add(2, 3) != 5 {
        t.Errorf("期望 5")
    }
}

// 表格驅動測試（推薦！）
func TestIsEven(t *testing.T) {
    tests := []struct {
        input int
        want  bool
    }{
        {2, true},
        {3, false},
        {0, true},
    }
    for _, tt := range tests {
        got := IsEven(tt.input)
        if got != tt.want {
            t.Errorf("IsEven(%d)=%t, want %t",
                tt.input, got, tt.want)
        }
    }
}
```

**指令：**
```bash
go test ./...        # 跑全部測試
go test -v           # 詳細輸出
go test -cover       # 覆蓋率
go test -run TestAdd # 只跑特定測試
```

---

## 16. 常用標準庫

| Package | 用途 | 常用函式 |
|---------|------|----------|
| `fmt` | 格式化輸出 | Println, Printf, Sprintf, Errorf |
| `strings` | 字串處理 | Contains, Split, Join, TrimSpace, ToLower |
| `strconv` | 型別轉換 | Atoi, Itoa, ParseInt, FormatInt |
| `errors` | 錯誤處理 | New, Is, As, Unwrap |
| `log` | 日誌 | Println, Printf, Fatal, Fatalf |
| `os` | 作業系統 | Getenv, Open, ReadFile, Exit |
| `net/http` | HTTP | Get, Post, ListenAndServe |
| `encoding/json` | JSON | Marshal, Unmarshal, NewEncoder |
| `time` | 時間 | Now, Sleep, Since, After |
| `sync` | 同步 | WaitGroup, Mutex, Once |
| `context` | 上下文 | Background, WithTimeout, WithCancel |
| `sort` | 排序 | Ints, Strings, Slice |

---

## 17. Gin 框架速查

```go
// 建立路由
r := gin.Default()

// HTTP 方法
r.GET("/path", handler)
r.POST("/path", handler)
r.PUT("/path/:id", handler)
r.DELETE("/path/:id", handler)

// 取得參數
c.Param("id")               // URL 路徑 /products/:id
c.Query("page")             // Query ?page=1
c.DefaultQuery("page", "1") // 有預設值
c.ShouldBindJSON(&req)      // JSON Body

// 回應
c.JSON(200, gin.H{"key": "value"})
c.String(200, "hello")

// Middleware
r.Use(middleware)
group.Use(middleware)

// 路由群組
api := r.Group("/api")
admin := r.Group("/admin")
admin.Use(authMiddleware)
```

---

## 18. Go 常見慣例

### 命名
```
檔案名: snake_case.go
Package: 小寫單字 (handler, service)
公開:    大寫開頭 (ProductHandler)
私有:    小寫開頭 (errorResponse)
Interface: 動詞+er (Reader, Writer, Stringer)
建構函式: New + 型別名 (NewProductHandler)
```

### 專案結構
```
cmd/         → 程式進入點
internal/    → 私有程式碼
  handler/   → HTTP 處理器
  service/   → 業務邏輯
  middleware/→ 中間件
  config/    → 設定
  db/        → 資料庫
```

### 慣用模式
```go
// 1. 錯誤一律往上回傳
if err != nil {
    return fmt.Errorf("context: %w", err)
}

// 2. 盡早 return（避免深層巢狀）
func handle(r Request) error {
    if r.ID == "" {
        return ErrInvalidInput
    }
    if r.Price < 0 {
        return ErrInvalidPrice
    }
    // 正常邏輯...
    return nil
}

// 3. Accept interfaces, return structs
func NewService(db Database) *Service {
    return &Service{db: db}
}

// 4. 用 context 傳遞 deadline
func GetProduct(ctx context.Context, id string) (*Product, error) {
    // ...
}
```

---

> 有問題隨時翻閱，熟了就直接看專案程式碼！
