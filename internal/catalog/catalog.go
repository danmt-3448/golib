package catalog

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

var titles []string

func init() {
	fmt.Println("catalog: init")
	titles = append(titles, "Dế Mèn phiêu lưu ký")
}

func Add(title string) int {
	titles = append(titles, normalize(title))
	return len(titles)
}

func normalize(s string) string { // chữ thường = unexported
	return strings.ToLower(s)
}

func Count(numb int) int {
	return numb
}

func NormalizeAuthor(name string) string {
	return cases.Title(language.Vietnamese).String(name)
}

// Borrow giảm số bản còn trên kệ; trả false nếu đã hết.
func Borrow(avaiblable *int) bool {
	if *avaiblable == 0 {
		return false
	}
	*avaiblable--
	return true
}

// Return tăng số bản còn trên kệ, không vượt quá tổng số bản.
func Return(avaiblable *int, copies int) {
	*avaiblable = min(*avaiblable+1, copies)
}
