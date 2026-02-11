// ============================================
// Ex10: 錯誤處理 — Go 的核心哲學
// ============================================
// 執行方式: go run ex10_error_handling.go
//
// 學習重點:
//   - error interface
//   - 建立錯誤: errors.New, fmt.Errorf
//   - 自定義錯誤型別
//   - errors.Is 和 errors.As
//   - 錯誤包裝 (wrapping)
//   - panic 和 recover（少用）

package main

import (
	"errors"
	"fmt"
	"strconv"
)

// === error 是一個 interface ===
// type error interface {
//     Error() string
// }

// === 定義哨兵錯誤（Sentinel Error）===
var (
	ErrNotFound     = errors.New("找不到資源")
	ErrUnauthorized = errors.New("未授權")
	ErrInvalidInput = errors.New("無效的輸入")
)

// === 自定義錯誤型別 ===
type ValidationError struct {
	Field   string
	Message string
}

// 實作 error interface
func (e *ValidationError) Error() string {
	return fmt.Sprintf("驗證錯誤 [%s]: %s", e.Field, e.Message)
}

type APIError struct {
	Code    int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API 錯誤 %d: %s", e.Code, e.Message)
}

func main() {
	// === 基本錯誤處理模式 ===
	fmt.Println("--- 基本錯誤處理 ---")

	// 這就是 Go 最經典的模式：if err != nil
	result, err := divide(10, 3)
	if err != nil {
		fmt.Printf("錯誤: %s\n", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", result)
	}

	_, err = divide(10, 0)
	if err != nil {
		fmt.Printf("錯誤: %s\n", err)
	}

	// === errors.New 和 fmt.Errorf ===
	fmt.Println("\n--- 建立錯誤 ---")

	// 簡單的錯誤
	err1 := errors.New("something went wrong")
	fmt.Println(err1)

	// 帶格式的錯誤
	id := "abc-123"
	err2 := fmt.Errorf("找不到 ID 為 %s 的商品", id)
	fmt.Println(err2)

	// === 錯誤包裝 (Wrapping) ===
	fmt.Println("\n--- 錯誤包裝 ---")

	// 用 %w 包裝錯誤（保留原始錯誤鏈）
	err = getUserByID("invalid-id")
	fmt.Printf("錯誤: %s\n", err)

	// errors.Is: 檢查錯誤鏈中是否包含特定錯誤
	if errors.Is(err, ErrNotFound) {
		fmt.Println("→ 這是一個 NotFound 錯誤")
	}

	// errors.As: 檢查錯誤鏈中是否有特定型別
	err = validateProduct("", -100)
	fmt.Printf("\n錯誤: %s\n", err)
	var valErr *ValidationError
	if errors.As(err, &valErr) {
		fmt.Printf("→ 驗證錯誤在欄位: %s\n", valErr.Field)
	}

	// === 實戰：多層錯誤處理 ===
	fmt.Println("\n--- 實戰：多層錯誤處理 ---")

	// 模擬一個請求流程: Handler → Service → Repository
	err = handleCreateOrder("", 0)
	if err != nil {
		fmt.Printf("最終錯誤: %s\n", err)

		// 解包看底層錯誤
		var apiErr *APIError
		if errors.As(err, &apiErr) {
			fmt.Printf("API 錯誤碼: %d\n", apiErr.Code)
		}
	}

	err = handleCreateOrder("user-123", 1500)
	if err != nil {
		fmt.Printf("錯誤: %s\n", err)
	} else {
		fmt.Println("訂單建立成功！")
	}

	// === 多個錯誤的處理 ===
	fmt.Println("\n--- 轉換與錯誤 ---")
	// 標準庫函式的錯誤處理
	if n, err := strconv.Atoi("123"); err != nil {
		fmt.Printf("轉換失敗: %s\n", err)
	} else {
		fmt.Printf("轉換成功: %d\n", n)
	}

	if _, err := strconv.Atoi("abc"); err != nil {
		fmt.Printf("轉換失敗: %s\n", err)
	}

	// === panic 和 recover（很少使用）===
	fmt.Println("\n--- panic & recover ---")
	fmt.Println("panic 用於不可恢復的錯誤（程式 bug）")
	fmt.Println("recover 用於攔截 panic（通常在 middleware 中）")

	// 安全地呼叫可能 panic 的函式
	result2 := safeCall(func() int {
		// 模擬 panic
		panic("something terrible happened")
	})
	fmt.Printf("safeCall 結果: %d（panic 被攔截了）\n", result2)

	// ========== 練習題 ==========
	fmt.Println("\n========== 練習題 ==========")

	// 練習 1: 寫一個函式驗證使用者註冊資料
	err = validateRegistration("", "bad-email", "123")
	fmt.Printf("驗證結果: %s\n", err)

	err = validateRegistration("David", "david@test.com", "password123")
	if err == nil {
		fmt.Println("驗證通過！")
	}
}

// --- 函式 ---

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, fmt.Errorf("除以零")
	}
	return a / b, nil
}

// 錯誤包裝範例
func getUserByID(id string) error {
	// 模擬查詢資料庫
	if id == "invalid-id" {
		// 用 %w 包裝哨兵錯誤
		return fmt.Errorf("getUserByID(%s): %w", id, ErrNotFound)
	}
	return nil
}

// 自定義錯誤範例
func validateProduct(title string, price int) error {
	if title == "" {
		return &ValidationError{Field: "title", Message: "標題不能為空"}
	}
	if price < 0 {
		return &ValidationError{Field: "price", Message: "價格不能為負數"}
	}
	return nil
}

// 多層錯誤處理
func handleCreateOrder(userID string, amount int) error {
	if userID == "" {
		return &APIError{Code: 400, Message: "缺少使用者 ID"}
	}
	if amount <= 0 {
		return &APIError{Code: 400, Message: "金額必須大於 0"}
	}
	// 模擬成功
	return nil
}

// panic recover 範例
func safeCall(fn func() int) (result int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("攔截到 panic: %v\n", r)
			result = 0
		}
	}()
	return fn()
}

// --- 練習題答案 ---

func validateRegistration(name, email, password string) error {
	if name == "" {
		return &ValidationError{Field: "name", Message: "名稱不能為空"}
	}
	if len(email) < 5 {
		return &ValidationError{Field: "email", Message: "Email 格式不正確"}
	}
	if len(password) < 6 {
		return &ValidationError{Field: "password", Message: "密碼至少 6 個字元"}
	}
	return nil
}
