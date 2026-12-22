package catalog

import (
	"testing"
	"time"
)

func TestLateFee(t *testing.T) {
	due := time.Date(2026, 10, 22, 9, 30, 0, 0, VN) // hạn trả: 22/10 giờ VN

	tests := []struct {
		name     string
		returned time.Time
		want     int
	}{
		{"đúng hạn 20:00 ngày hạn", time.Date(2026, 10, 22, 20, 0, 0, 0, VN), 0},
		{"00:05 ngày hôm sau", time.Date(2026, 10, 23, 0, 5, 0, 0, VN), 5_000},
		{"trễ 3 ngày", time.Date(2026, 10, 25, 10, 0, 0, 0, VN), 15_000},
		{"trễ 30 ngày", time.Date(2026, 11, 21, 10, 0, 0, 0, VN), 100_000},
		// 17:30 UTC ngày hạn = 00:30 VN ngày hôm sau -> trễ 1 ngày theo lịch VN
		{"17:30 UTC ngày hạn", time.Date(2026, 10, 22, 17, 30, 0, 0, time.UTC), 5_000},
	}
	for _, tc := range tests {
		if got := LateFeeFor(due, tc.returned); got != tc.want {
			t.Errorf("%s: LateFeeFor = %d, want %d", tc.name, got, tc.want)
		}
	}
}
