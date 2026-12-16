package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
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

type Catalog struct {
	books  []Book
	byISBN map[string]int
}

func NewCatalog() *Catalog {
	return &Catalog{byISBN: make(map[string]int)}
}

var ErrDuplicate = errors.New("trùng ISBN")

func (c *Catalog) Add(b Book) error {
	if _, ok := c.byISBN[b.ISBN]; ok {
		return ErrDuplicate
	}
	c.byISBN[b.ISBN] = len(c.books)
	c.books = append(c.books, b)
	return nil
}

func (c *Catalog) Find(isbn string) (Book, bool) {
	i, ok := c.byISBN[isbn]
	if !ok {
		return Book{}, false
	}

	return c.books[i], true
}

func (c *Catalog) Remove(isbn string) bool {
	i := slices.IndexFunc(c.books, func(b Book) bool {
		return b.ISBN == isbn
	})
	if i < 0 {
		return false
	}

	c.books = slices.Delete(c.books, i, i+1)
	clear(c.byISBN)
	for i2, b2 := range c.books {
		c.byISBN[b2.ISBN] = i2
	}
	return true
}

func (c *Catalog) CountByGenre() map[Genre]int {
	counts := make(map[Genre]int)
	for _, b := range c.books {
		counts[b.Genre]++
	}
	return counts
}

// GroupByGenre() map[Genre][]Book;
func (c *Catalog) GroupByGenre() map[Genre][]Book {
	group := make(map[Genre][]Book)
	for _, b := range c.books {
		group[b.Genre] = append(group[b.Genre], b)
	}
	return group

}

func (c *Catalog) SortedByYear() []Book {
	out := slices.Clone(c.books)
	slices.SortFunc(out, func(a, b Book) int {
		return cmp.Or(
			cmp.Compare(b.Year, a.Year),
			cmp.Compare(a.Title, b.Title),
		)
	})
	return out
}

func (c *Catalog) ByAuthor(name string) []Book {
	listBook := []Book{}
	for _, b := range c.books {
		if b.Author == name {
			listBook = append(listBook, b)
		}
	}

	return listBook
}

func (g Genre) String() string {
	switch g {
	case Fiction:
		return "Fiction"
	case Science:
		return "Science"
	case History:
		return "History"
	case Tech:
		return "Tech"
	}
	return fmt.Sprintf("Genre(%d)", int(g))
}

// Valid: method trên kiểu không phải struct
func (g Genre) Valid() bool { return g >= Fiction && g <= Tech }
