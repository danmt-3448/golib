package catalog

import (
	"errors"
	"testing"
)

// borrow_test.go — test bảng, so sánh bằng errors.Is
func TestBorrowErrors(t *testing.T) {
	lib := NewLibrary(
		&Book{ID: 1, Title: "Clean Code", Copies: 1, Available: 0},
		&Book{ID: 2, Title: "Go in Action", Copies: 9, Available: 9},
	)
	for range MaxLoans { // bạn đọc 7 mượn đủ 3 cuốn
		if err := lib.Borrow(2, 7); err != nil {
			t.Fatal(err)
		}
	}
	tests := []struct {
		name           string
		member, bookID int
		want           error
	}{
		{"không có sách", 1, 99, ErrNotFound},
		{"hết bản", 1, 1, ErrNoCopies},
		{"quá giới hạn", 7, 2, ErrLimitReached},
		{"hợp lệ", 1, 2, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := lib.Borrow(tc.bookID, tc.member)
			if !errors.Is(err, tc.want) {
				t.Errorf("Borrow() = %v, want %v", err, tc.want)
			}
		})
	}
}
