package store

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"

	"github.com/danmt-3448/golib/internal/catalog"
)

type Store interface {
	ListBooks(ctx context.Context) ([]catalog.Book, error)
	GetBook(ctx context.Context, id int) (catalog.Book, error)
	AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error)
	Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan,
		error)
}

type MemberStore struct {
	mu     sync.RWMutex // handler chạy đồng thời (bài 9) nên phải khoá
	books  map[int]catalog.Book
	loans  map[int]int // memberID -> số sách đang mượn
	nextID int
}

func NewMemoryStore() *MemberStore {
	return &MemberStore{
		books:  map[int]catalog.Book{},
		loans:  map[int]int{},
		nextID: 1,
	}
}

func (s *MemberStore) ListBooks(ctx context.Context) ([]catalog.Book, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}

func (s *MemberStore) GetBook(ctx context.Context, id int) (catalog.Book, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	if !ok {
		return catalog.Book{}, catalog.ErrNotFound
	}
	return b, nil
}

func (s *MemberStore) AddBook(ctx context.Context, b catalog.Book) (catalog.Book, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, existing := range s.books {
		if existing.ISBN == b.ISBN {
			return catalog.Book{}, catalog.ErrDuplicateISBN
		}
	}
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b, nil
}

func (s *MemberStore) Borrow(ctx context.Context, bookID, memberID int) (catalog.Loan, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.books[bookID]
	if !ok {
		return catalog.Loan{}, catalog.ErrNotFound
	}
	if s.loans[memberID] >= catalog.MaxLoans { // vượt giới hạn mượn -> 409
		return catalog.Loan{}, catalog.ErrLimitReached
	}
	if !b.Borrow() { // giảm Available, false nếu đã hết bản
		return catalog.Loan{}, catalog.ErrNoCopies
	}
	s.books[bookID] = b   // lưu lại bản đã giảm Available
	s.loans[memberID]++   // ghi nhận member đang mượn thêm 1 sách
	now := time.Now()
	return catalog.Loan{
		BookID:     bookID,
		MemberID:   memberID,
		BorrowedAt: now,
		DueAt:      now.Add(catalog.LoanDays * 24 * time.Hour),
	}, nil
}

// ---- Các method cũ (bài 7/12): dùng bởi store_test.go và handler.go/mux.go ----

func (s *MemberStore) Add(b catalog.Book) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	b.ID = s.nextID
	s.nextID++
	s.books[b.ID] = b
	return b.ID
}

func (s *MemberStore) Get(id int) (catalog.Book, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, ok := s.books[id]
	return b, ok
}

func (s *MemberStore) Update(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.books[b.ID]; !ok {
		return false
	}
	s.books[b.ID] = b
	return true
}

func (s *MemberStore) List() []catalog.Book {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]catalog.Book, 0, len(s.books))
	for _, b := range s.books {
		out = append(out, b)
	}
	slices.SortFunc(out, func(a, b catalog.Book) int {
		return cmp.Compare(a.ID, b.ID)
	})
	return out
}
