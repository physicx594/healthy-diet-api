# Go 練習版教學

每個檔案都是獨立的，可以單獨執行。建議按順序學習。

## 執行方式

```bash
cd golang-tutorial/exercises
go run ex01_hello_world.go
```

## 目錄

| # | 檔案 | 主題 | 難度 |
|---|------|------|------|
| 01 | `ex01_hello_world.go` | Hello World、fmt 輸出 | ★ |
| 02 | `ex02_variables.go` | 變數、型別、常數 | ★ |
| 03 | `ex03_conditions.go` | if/else、switch | ★ |
| 04 | `ex04_loops.go` | for 迴圈、range | ★ |
| 05 | `ex05_functions.go` | 函式、多回傳值、defer | ★★ |
| 06 | `ex06_structs.go` | Struct、方法、JSON tag | ★★ |
| 07 | `ex07_slices_maps.go` | Slice、Map 操作 | ★★ |
| 08 | `ex08_pointers.go` | 指標、值傳遞 vs 指標傳遞 | ★★ |
| 09 | `ex09_interfaces.go` | Interface、多型、型別斷言 | ★★★ |
| 10 | `ex10_error_handling.go` | 錯誤處理、自定義錯誤 | ★★★ |
| 11 | `ex11_goroutines.go` | Goroutine、Channel、Mutex | ★★★ |
| 12 | `ex12_packages.go` | Package、Module、專案結構 | ★★ |
| 13 | `ex13_json_http.go` | JSON 處理、HTTP Server | ★★★ |
| 14 | `ex14_testing.go` | 測試、表格驅動測試 | ★★ |
| 15 | `ex15_gin_basics.go` | Gin 框架（你的專案用的） | ★★★ |

## 學習建議

1. **先跑一次**：每個檔案先 `go run` 看看輸出
2. **讀註解**：每個概念都有中文說明
3. **改程式碼**：試著修改範例，看看會怎樣
4. **做練習**：每個檔案底部都有練習題
5. **對照專案**：學完後看 `internal/` 裡的實際程式碼
