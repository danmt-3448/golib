package catalog

import "time"

var VN, _ = time.LoadLocation("Asia/Ho_Chi_Minh")

// DueDate: hạn trả = ngày mượn + 14 ngày lịch
func DueDate(borrowed time.Time) time.Time {
	return borrowed.AddDate(0, 0, LoanDays)
}

// dateOf lấy ngày lịch của t theo múi giờ loc (bỏ giờ phút)
func dateOf(t time.Time, loc *time.Location) time.Time {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// LateDays: số ngày trễ theo ngày lịch VN (biến package VN)
func LateDays(due, returned time.Time) int {
	d, r := dateOf(due, VN), dateOf(returned, VN)
	if !r.After(d) {
		return 0
	}
	return int(r.Sub(d) / (24 * time.Hour))
}

// LateFee: phí trễ hạn theo SỐ NGÀY (dùng lại từ bài 3).
func LateFee(daysLate int) int {
	if daysLate <= 0 {
		return 0
	}
	return min(daysLate*FinePerDay, MaxFine)
}

// LateFeeFor: phí trễ cho một phiếu, tính theo ngày lịch VN.
func LateFeeFor(due, returned time.Time) int {
	return LateFee(LateDays(due, returned))
}
