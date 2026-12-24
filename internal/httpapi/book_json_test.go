package httpapi

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/danmt-3448/golib/internal/catalog"
)

// TestBookJSON: so khớp chuỗi JSON chính xác cho hợp đồng dữ liệu API.
func TestBookJSON(t *testing.T) {
	t.Run("sách đủ trường", func(t *testing.T) {
		b := catalog.Book{
			ID:     1,
			ISBN:   "9780134190440",
			Title:  "The Go Programming Language",
			Author: "Donovan, Kernighan",
			Year:   2015,
			Genre:  catalog.Tech,
			Copies: 2, Available: 1,
		}
		want := `{"id":1,"isbn":"9780134190440","title":"The Go Programming Language","author":"Donovan, Kernighan","year":2015,"genre":"tech","copies":2,"available":1}`
		assertJSON(t, b, want)
	})

	t.Run("thiếu author và year", func(t *testing.T) {
		// Author rỗng -> omitempty bỏ khoá; Year = 0 -> omitzero bỏ khoá.
		b := catalog.Book{
			ID:     2,
			ISBN:   "9786041000001",
			Title:  "Dế Mèn phiêu lưu ký",
			Genre:  catalog.Fiction,
			Copies: 1, Available: 1,
		}
		want := `{"id":2,"isbn":"9786041000001","title":"Dế Mèn phiêu lưu ký","genre":"fiction","copies":1,"available":1}`
		assertJSON(t, b, want)
	})

	t.Run("phiếu chưa trả", func(t *testing.T) {
		// ReturnedAt nil -> omitempty bỏ hẳn khoá returned_at.
		ict := time.FixedZone("ICT", 7*3600)
		borrowed := time.Date(2026, 10, 8, 9, 30, 0, 0, ict)
		l := LoanJSON{
			ID: 1, BookID: 1, MemberID: 2,
			BorrowedAt: borrowed,
			DueAt:      Date(borrowed.AddDate(0, 0, 14)), // 2026-10-22
		}
		want := `{"id":1,"book_id":1,"member_id":2,"borrowed_at":"2026-10-08T09:30:00+07:00","due_at":"2026-10-22"}`
		assertJSON(t, l, want)
	})
}

func assertJSON(t *testing.T, v any, want string) {
	t.Helper()
	got, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal lỗi: %v", err)
	}
	if string(got) != want {
		t.Errorf("JSON lệch:\n got: %s\nwant: %s", got, want)
	}
}
