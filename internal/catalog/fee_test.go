package catalog

import "testing"

func TestLateFee2(t *testing.T) {
	tests := []struct {
		days, want int
	}{
		{-3, 0}, // âm → next
		{0, 0},  // 0 ngày → next
		{1, 5_000},
		{19, 95_000},
		{20, 100_000},
		{45, 100_000},
	}
	for _, tc := range tests {
		if got := LateFee(tc.days); got != tc.want {
			t.Errorf("LateFee(%d) = %d, want %d", tc.days, got, tc.want)
		}
	}
}
