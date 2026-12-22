package catalog

import "testing"

func TestTotalFine(t *testing.T) {
	// không đối số → 0
	if got := TotalFine(); got != 0 {
		t.Errorf("TotalFine() = %d, want 0", got)
	}

	// hai đối số → cộng lại
	if got := TotalFine(5_000, 15_000); got != 20_000 {
		t.Errorf("TotalFine(5000, 15000) = %d, want 20000", got)
	}

	// truyền slice bằng fees...
	fees := []int{1_000, 2_000, 3_000}
	if got := TotalFine(fees...); got != 6_000 {
		t.Errorf("TotalFine(fees...) = %d, want 6000", got)
	}
}
