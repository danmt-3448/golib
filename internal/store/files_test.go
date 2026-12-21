package store

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/danmt-3448/golib/internal/catalog"
)

func TestLoadSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "books.csv")

	// file chưa tồn tại → catalog rỗng, không lỗi
	empty, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile file chưa có phải không lỗi, có: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("muốn catalog rỗng, có %d sách", len(empty))
	}

	// ghi rồi đọc lại phải khớp
	books := []catalog.Book{
		{ID: 1, ISBN: "9780262033848", Title: "Introduction to Algorithms, 3rd",
			Author: "CLRS", Year: 2009, Genre: catalog.Tech, Copies: 5, Available: 3},
		{ID: 2, ISBN: "9780132350884", Title: "Clean Code",
			Author: "Robert Martin", Year: 2008, Genre: catalog.Tech, Copies: 4, Available: 2},
	}
	if err := SaveFile(path, books); err != nil {
		t.Fatalf("SaveFile lỗi: %v", err)
	}
	got, err := LoadFile(path)
	if err != nil {
		t.Fatalf("LoadFile lỗi: %v", err)
	}
	if !reflect.DeepEqual(got, books) {
		t.Fatalf("round-trip lệch:\n muốn: %+v\n có:   %+v", books, got)
	}
}
