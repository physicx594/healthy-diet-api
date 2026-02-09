package service

import "math"

type Pagination struct {
	TotalPages  int  `json:"total_pages"`
	CurrentPage int  `json:"current_page"`
	HasPre      bool `json:"has_pre"`
	HasNext     bool `json:"has_next"`
	Category    string `json:"category,omitempty"`
}

const PageSize = 10

// CalcPagination 計算分頁資訊
func CalcPagination(totalCount int64, page int, category string) Pagination {
	totalPages := int(math.Ceil(float64(totalCount) / float64(PageSize)))
	if totalPages < 1 {
		totalPages = 1
	}

	return Pagination{
		TotalPages:  totalPages,
		CurrentPage: page,
		HasPre:      page > 1,
		HasNext:     page < totalPages,
		Category:    category,
	}
}

// CalcOffset 計算 SQL OFFSET 值
func CalcOffset(page int) int {
	if page < 1 {
		page = 1
	}
	return (page - 1) * PageSize
}
