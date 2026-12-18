package catalog

import (
	"cmp"
	"fmt"
	"slices"
)

type Library struct {
	books map[int]*Book
	loans map[int]int
}

func NewLibrary(books ...*Book) *Library {
	l := &Library{books: map[int]*Book{}, loans: map[int]int{}}
	for _, b := range books {
		l.books[b.ID] = b
	}
	return l
}

func (l *Library) Borrow(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return fmt.Errorf("borrow book %d: %w", bookID, ErrNotFound)
	}
	if l.loans[memberID] >= MaxLoans {
		return fmt.Errorf("member %d: %w", memberID, ErrLimitReached)
	}
	if b.Available == 0 {
		return fmt.Errorf("book %q: %w", b.Title, ErrNoCopies)
	}

	b.Available--
	l.loans[memberID]++
	return nil
}

func (l *Library) List() []*Book {
	out := make([]*Book, 0, len(l.books))
	for _, b := range l.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b *Book) int { return cmp.Compare(a.ID, b.ID) })
	return out
}

// Return: tăng lại Available và trả suất mượn cho bạn đọc; lỗi nếu không có sách.
func (l *Library) Return(bookID, memberID int) error {
	b, ok := l.books[bookID]
	if !ok {
		return fmt.Errorf("return book %d: %w", bookID, ErrNotFound)
	}
	if b.Available >= b.Copies { // đủ trên kệ -> không bản nào đang được mượn
		return fmt.Errorf("book %d: %w", bookID, ErrNotBorrowed)
	}
	b.Available++
	if l.loans[memberID] > 0 { // trả lại suất mượn, không cho âm
		l.loans[memberID]--
	}
	return nil
}
