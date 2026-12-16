package catalog

import "time"

type Loan struct {
	BookID     int
	MemberID   int
	ReturnedAt *time.Time // nil = chưa trả
}

func (l Loan) IsReturned() bool { return l.ReturnedAt != nil }

func (l *Loan) MarkReturned(t time.Time) { l.ReturnedAt = &t }
