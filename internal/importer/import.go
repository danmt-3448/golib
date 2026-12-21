package importer

import (
	"sync"
	"sync/atomic"

	"github.com/danmt-3448/golib/internal/catalog"
)

type SafeStore struct {
	mu    sync.RWMutex
	books map[string]catalog.Book
}

func NewSafeStore() *SafeStore {
	return &SafeStore{books: map[string]catalog.Book{}}
}

// Add
func (s *SafeStore) Add(b catalog.Book) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, dup := s.books[b.ISBN]; dup {
		return false
	}
	s.books[b.ISBN] = b
	return true
}

func (s *SafeStore) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.books)
}

// ImportAll: worker pool đọc từ jobs, ghi vào SafeStore
func ImportAll(lines []string, workers int, st *SafeStore) (added, bad int) {
	jobs := make(chan string)
	var nAdded, nBad atomic.Int64
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for ln := range jobs {
				b, err := catalog.SafeParse(ln) // "ISBN;Title;Year"
				if err != nil {
					nBad.Add(1)
					continue
				}
				if st.Add(b) {
					nAdded.Add(1)
				}
			}
		})
	}
	for _, ln := range lines {
		jobs <- ln
	}
	close(jobs) // báo cho worker: hết việc
	wg.Wait()
	return int(nAdded.Load()), int(nBad.Load())
}
