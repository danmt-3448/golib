package httpapi

import (
	"strings"

	"github.com/danmt-3448/golib/internal/catalog"
)

// createBookReq là DTO cho POST /books: KHÔNG có ID/Available để client
// không tự đặt được giá trị do server kiểm soát.
type createBookReq struct {
	ISBN   string        `json:"isbn"`
	Title  string        `json:"title"`
	Author string        `json:"author"`
	Year   int           `json:"year"`
	Genre  catalog.Genre `json:"genre"`
	Copies int           `json:"copies"`
}

// validate trả map "field -> lý do" (rỗng nghĩa là hợp lệ).
func (in createBookReq) validate() map[string]string {
	errs := map[string]string{}
	if !isISBN13(in.ISBN) {
		errs["isbn"] = "phải đủ 13 chữ số"
	}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "không được rỗng"
	}
	if in.Copies < 1 {
		errs["copies"] = "phải >= 1"
	}
	return errs
}

// isISBN13: đúng 13 ký tự và toàn chữ số.
func isISBN13(s string) bool {
	if len(s) != 13 {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
