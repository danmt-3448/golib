package catalog

import (
	"fmt"
	"strings"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const MaxLoads = 3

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
