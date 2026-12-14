package catalog

import "testing"

func TestFilter(t *testing.T) {
	type book struct {
		Title     string
		Available int
	}
	books := []book{
		{"Go", 2},
		{"SQL", 0},
		{"AI", 1},
	}

	got := Filter(books, func(b book) bool { return b.Available > 0 })
	if len(got) != 2 {
		t.Fatalf("Filter trả %d sách, want 2", len(got))
	}
	if got[0].Title != "Go" || got[1].Title != "AI" {
		t.Errorf("Filter trả %v, want [Go AI]", got)
	}
}

func TestMaxOfInt(t *testing.T) {
	got, ok := MaxOf([]int{2019, 2023, 2021})
	if got != 2023 || !ok {
		t.Errorf("MaxOf(int) = %d, %v; want 2023, true", got, ok)
	}
}

func TestMaxOfString(t *testing.T) {
	got, ok := MaxOf([]string{"SQL", "Go", "AI"})
	if got != "SQL" || !ok {
		t.Errorf("MaxOf(string) = %q, %v; want \"SQL\", true", got, ok)
	}
}

func TestMaxOfEmpty(t *testing.T) {
	got, ok := MaxOf([]int{})
	if got != 0 || ok {
		t.Errorf("MaxOf(rỗng) = %d, %v; want 0, false", got, ok)
	}
}
