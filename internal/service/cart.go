package service

import "math"

// CalcFinalTotal 計算折扣後金額
// percent 是「付款百分比」，例如 80 表示八折（付 80%）
func CalcFinalTotal(total int, percent int) int {
	if percent <= 0 || percent >= 100 {
		return total
	}
	return int(math.Round(float64(total) * float64(percent) / 100))
}
