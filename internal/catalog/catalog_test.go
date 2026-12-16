package catalog

import (
	"testing"
)

func TestNormalizeAuthor(t *testing.T) {
	got := NormalizeAuthor("nguyễn nhật ánh")
	want := "Nguyễn Nhật Ánh"
	if got != want {
		t.Errorf("banner (%q) = %q, want %q", "0.1", got, want)
	}
}

func TestCatalogOps(t *testing.T) {
	c := NewCatalog()
	books := []Book{
		{ID: 1, ISBN: "1111111111111", Title: "Book 1"},
		{ID: 2, ISBN: "2222222222222", Title: "Book 2"},
		{ID: 3, ISBN: "3333333333333", Title: "Book 3"},
		{ID: 4, ISBN: "4444444444444", Title: "Book 4"},
		{ID: 5, ISBN: "5555555555555", Title: "Book 5"},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			t.Fatalf("nạp %s: %v", b.ISBN, err)
		}
	}

	// thêm trùng ISBN
	if err := c.Add(Book{ISBN: "3333333333333"}); err != ErrDuplicate {
		t.Errorf("thêm trùng: got %v, want ErrDuplicate", err)
	}
	// xoá sách thứ 2
	if !c.Remove("2222222222222") {
		t.Error("xoá sách thứ 2: want true")
	}
	// xoá ISBN không tồn tại
	if c.Remove("9999999999999") {
		t.Error("xoá ISBN lạ: want false")
	}
	// find sách thứ 5
	if _, ok := c.Find("5555555555555"); !ok {
		t.Error("find sách thứ 5: want found")
	}
}

// 5 sách mẫu dùng chung cho các test bài 3.
func sampleCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := NewCatalog()
	books := []Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: Fiction},
		{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Trịnh Xuân Thuận", Year: 2020, Genre: Science},
		{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: Fiction},
		{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: History},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: Tech},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			t.Fatalf("nạp %s: %v", b.ISBN, err)
		}
	}
	return c
}

func TestSortedByYear(t *testing.T) {
	c := sampleCatalog(t)
	got := c.SortedByYear()

	wantTitles := []string{"Go", "Vũ trụ", "Dế Mèn phiêu lưu ký", "Số Đỏ", "Đại Việt sử ký"}
	if len(got) != len(wantTitles) {
		t.Fatalf("len = %d, want %d", len(got), len(wantTitles))
	}
	for i, want := range wantTitles {
		if got[i].Title != want {
			t.Errorf("vị trí %d: got %q, want %q", i, got[i].Title, want)
		}
	}

	cases := []struct {
		name string
		idx  int
		want Book
	}{
		{"mới nhất", 0, Book{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: Tech}},
		{"cũ nhất", 4, Book{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: History}},
	}
	for _, tc := range cases {
		if got[tc.idx] != tc.want { // Book so sánh được bằng == vì mọi field đều comparable
			t.Errorf("%s: got %+v, want %+v", tc.name, got[tc.idx], tc.want)
		}
	}
}

func TestSortedByYearGiuGoc(t *testing.T) {
	c := sampleCatalog(t)
	_ = c.SortedByYear()
	if len(c.books) == 0 || c.books[0].Title != "Dế Mèn phiêu lưu ký" {
		t.Errorf("thứ tự gốc đổi: phần tử đầu = %q, want %q", c.books[0].Title, "Dế Mèn phiêu lưu ký")
	}
}

func TestByAuthorRong(t *testing.T) {
	c := sampleCatalog(t)
	got := c.ByAuthor("không có")
	if got == nil {
		t.Error("ByAuthor rỗng trả nil, want slice rỗng khác nil")
	}
	if len(got) != 0 {
		t.Errorf("len = %d, want 0", len(got))
	}
}

func TestBorrow(t *testing.T) {
	b := Book{Title: "Go", Copies: 2, Available: 1}

	// lần 1 còn sách: trả true, avail giảm còn 0
	if got := b.Borrow(); !got || b.Available != 0 {
		t.Errorf("lần 1: got=%v b.Available=%d, want true & 0", got, b.Available)
	}

	// lần 2 hết sách: trả false, b.Available giữ 0
	if got := b.Borrow(); got || b.Available != 0 {
		t.Errorf("lần 2: got=%v b.Available=%d, want false & 0", got, b.Available)
	}
}
