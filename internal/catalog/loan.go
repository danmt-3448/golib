package catalog

import "time"

type Loan struct {
	BookID     int
	MemberID   int
	BorrowedAt time.Time  // thời điểm mượn
	DueAt      time.Time  // hạn trả = BorrowedAt + LoanDays
	ReturnedAt *time.Time // nil = chưa trả
}

func (l Loan) IsReturned() bool { return l.ReturnedAt != nil }

func (l *Loan) MarkReturned(t time.Time) { l.ReturnedAt = &t }
