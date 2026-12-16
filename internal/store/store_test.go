package store

import (
	"testing"

	"github.com/danmt-3448/golib/internal/catalog"
)

func TestStore(t *testing.T) {
	s := NewMemoryStore()

	t.Run("Add tăng ID 1,2,3", func(t *testing.T) {
		for i := 1; i <= 3; i++ {
			if got := s.Add(catalog.Book{}); got != i {
				t.Errorf("Add lần %d = %d, muốn %d", i, got, i)
			}
		}
	})

	t.Run("GET ID không tồn tại → false", func(t *testing.T) {
		if _, ok := s.Get(999); ok {
			t.Error("Get(999) ok = true, muốn false")
		}
	})

	t.Run("Update ID lạ → false", func(t *testing.T) {
		if s.Update(catalog.Book{ID: 999}) {
			t.Error("Update(ID=999) = true, muốn false")
		}
	})

	t.Run("List sắp theo ID", func(t *testing.T) {
		got := s.List()
		for i := 1; i < len(got); i++ {
			if got[i-1].ID > got[i].ID {
				t.Errorf("chưa sắp: %d trước %d", got[i-1].ID, got[i].ID)
			}
		}
	})
}
