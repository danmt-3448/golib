package store

import "testing"

func TestRepoPutGet(t *testing.T) {
	r := NewRepo[string, Book]()
	r.Put("111", Book{"111", "Go", 2023})
	r.Put("222", Book{"222", "SQL", 2019})

	got, ok := r.Get("111")
	if !ok {
		t.Fatalf("Get(\"111\") ok = false, want true")
	}
	if got.Title != "Go" {
		t.Errorf("Get(\"111\").Title = %q, want \"Go\"", got.Title)
	}
}

func TestRepoGetMissing(t *testing.T) {
	r := NewRepo[string, Book]()
	r.Put("111", Book{"111", "Go", 2023})

	got, ok := r.Get("000")
	if ok {
		t.Errorf("Get(\"000\") ok = true, want false")
	}
	if got != (Book{}) {
		t.Errorf("Get(\"000\") = %v, want Book{}", got)
	}
}

func TestRepoDeleteLen(t *testing.T) {
	r := NewRepo[string, Book]()
	r.Put("111", Book{"111", "Go", 2023})
	r.Put("222", Book{"222", "SQL", 2019})

	before := r.Len()
	r.Delete("111")
	if got := r.Len(); got != before-1 {
		t.Errorf("Len sau Delete = %d, want %d", got, before-1)
	}
}

func TestRepoIndependent(t *testing.T) {
	books := NewRepo[string, Book]()
	members := NewRepo[int, Member]()

	books.Put("111", Book{"111", "Go", 2023})

	if got := members.Len(); got != 0 {
		t.Errorf("members.Len() = %d, want 0 (độc lập với books)", got)
	}

	members.Put(1, Member{1, "An"})
	if got := books.Len(); got != 1 {
		t.Errorf("books.Len() = %d, want 1 (không bị members ảnh hưởng)", got)
	}
}
