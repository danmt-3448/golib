package httpapi

import "time"

// LoanJSON: hình JSON của một phiếu mượn trong hợp đồng dữ liệu API.
// returned_at dùng *time.Time + omitempty: phiếu chưa trả (nil) thì mất hẳn khoá.
type LoanJSON struct {
	ID         int        `json:"id"`
	BookID     int        `json:"book_id"`
	MemberID   int        `json:"member_id"`
	BorrowedAt time.Time  `json:"borrowed_at"` // RFC 3339
	DueAt      Date       `json:"due_at"`      // hạn trả = ngày mượn + 14 ngày
	ReturnedAt *time.Time `json:"returned_at,omitempty"`
}
