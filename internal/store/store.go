package store

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/danmt-3448/golib/internal/catalog"
)

type BookReader interface {
	Get(id int) (catalog.Book, bool)
	List() []catalog.Book
}

type BookWriter interface {
	Add(b catalog.Book) int
	Update(catalog.Book) bool
}

type Store interface {
	BookReader
	BookWriter
}

type MemberStore struct {
	books  map[int]catalog.Book
	nextID int
}

func NewMemoryStore() *MemberStore {
	return &MemberStore{books: map[int]catalog.Book{}, nextID: 1}
}

func (s *MemberStore) Add(b catalog.Book) int {
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b.ID
}

func (s *MemberStore) Get(id int) (catalog.Book, bool) {
	b, ok := s.books[id]
	return b, ok
}

func (s *MemberStore) Update(b catalog.Book) bool {
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

func (s *MemberStore) List() []catalog.Book {
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}

	slices.SortFunc(out, func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})

	return out
}

func CountAvailable(s Store) int {
	n := 0
	for _, b := range s.List() {
		n += b.Available
	}
	return n
}

func Report(r BookReader) string {
	total, avail := 0, 0
	for _, b := range r.List() {
		total += b.Copies
		avail += b.Available
	}
	return fmt.Sprintf("%d/%d bản trên kệ", avail, total)
}
