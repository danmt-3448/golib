package catalog

// LateFee tính phí trễ hạn cho số ngày trễ.
func LateFee(daysLate int) int {
	switch {
	case daysLate <= 0:
		return 0
	default:
		return min(daysLate*FinePerDay, MaxFine)
	}
}

func TotalLateFee(days ...int) int {
	total := 0
	for _, d := range days {
		if d <= 0 {
			continue // bỏ qua phiếu đúng hạn
		}
		total += LateFee(d)
	}
	return total
}
