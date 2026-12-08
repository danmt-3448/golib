package catalog

import "testing"

func TestNormalizeAuthor(t *testing.T) {
	got := NormalizeAuthor("nguyễn nhật ánh")
	want := "Nguyễn Nhật Ánh"
	if got != want {
		t.Errorf("banner (%q) = %q, want %q", "0.1", got, want)
	}
}
