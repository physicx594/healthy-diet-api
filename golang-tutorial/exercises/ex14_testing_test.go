// ============================================
// Ex14: 測試檔案
// ============================================
// 執行: go test -v -run Test ex14_testing.go ex14_testing_test.go

package main

import "testing"

// === 基本測試 ===
func TestAdd(t *testing.T) {
	result := Add(2, 3)
	if result != 5 {
		t.Errorf("Add(2, 3) = %d; 期望 5", result)
	}
}

// === 表格驅動測試（Go 最推薦的方式！）===
func TestIsEven(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected bool
	}{
		{"正偶數", 4, true},
		{"正奇數", 3, false},
		{"零", 0, true},
		{"負偶數", -2, true},
		{"負奇數", -3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsEven(tt.input)
			if result != tt.expected {
				t.Errorf("IsEven(%d) = %t; 期望 %t", tt.input, result, tt.expected)
			}
		})
	}
}

func TestAbs(t *testing.T) {
	tests := []struct {
		input    int
		expected int
	}{
		{5, 5},
		{-5, 5},
		{0, 0},
		{-100, 100},
	}

	for _, tt := range tests {
		result := Abs(tt.input)
		if result != tt.expected {
			t.Errorf("Abs(%d) = %d; 期望 %d", tt.input, result, tt.expected)
		}
	}
}

// === 測試錯誤情況 ===
func TestCalcDiscount(t *testing.T) {
	tests := []struct {
		name            string
		price           float64
		discountPercent float64
		expected        float64
		wantErr         bool
	}{
		{"正常折扣", 1000, 20, 800, false},
		{"無折扣", 1000, 0, 1000, false},
		{"全額折扣", 1000, 100, 0, false},
		{"負數價格", -100, 20, 0, true},
		{"折扣超過100", 1000, 150, 0, true},
		{"負數折扣", 1000, -10, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := CalcDiscount(tt.price, tt.discountPercent)
			if tt.wantErr {
				if err == nil {
					t.Errorf("預期錯誤，但沒有收到錯誤")
				}
				return
			}
			if err != nil {
				t.Errorf("不預期的錯誤: %s", err)
				return
			}
			if result != tt.expected {
				t.Errorf("CalcDiscount(%.0f, %.0f) = %.0f; 期望 %.0f",
					tt.price, tt.discountPercent, result, tt.expected)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		email    string
		expected bool
	}{
		{"user@example.com", true},
		{"a@b.c", true},
		{"", false},
		{"abc", false},
		{"@example.com", false},
		{"user@", false},
		{"user@com", false},
	}

	for _, tt := range tests {
		t.Run(tt.email, func(t *testing.T) {
			result := ValidateEmail(tt.email)
			if result != tt.expected {
				t.Errorf("ValidateEmail(%q) = %t; 期望 %t", tt.email, result, tt.expected)
			}
		})
	}
}

func TestCalcPagination(t *testing.T) {
	tests := []struct {
		name              string
		total, page, size int
		wantPages         int
		wantOffset        int
	}{
		{"第一頁", 25, 1, 10, 3, 0},
		{"第二頁", 25, 2, 10, 3, 10},
		{"最後一頁", 25, 3, 10, 3, 20},
		{"剛好整除", 30, 3, 10, 3, 20},
		{"頁碼小於1", 25, 0, 10, 3, 0},
		{"pageSize為0", 25, 1, 0, 3, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pages, offset := CalcPagination(tt.total, tt.page, tt.size)
			if pages != tt.wantPages {
				t.Errorf("totalPages = %d; 期望 %d", pages, tt.wantPages)
			}
			if offset != tt.wantOffset {
				t.Errorf("offset = %d; 期望 %d", offset, tt.wantOffset)
			}
		})
	}
}

// === Benchmark 測試 ===
func BenchmarkAdd(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Add(100, 200)
	}
}
