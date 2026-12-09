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

func TestBorrow(t *testing.T) {
	avail := 1

	// lần 1 còn sách: trả true, avail giảm còn 0
	if got := Borrow(&avail); !got || avail != 0 {
		t.Errorf("lần 1: got=%v avail=%d, want true & 0", got, avail)
	}

	// lần 2 hết sách: trả false, avail giữ 0
	if got := Borrow(&avail); got || avail != 0 {
		t.Errorf("lần 2: got=%v avail=%d, want false & 0", got, avail)
	}
}
