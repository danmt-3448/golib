package importer

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

// go test ./internal/importer -run TestCounterRace -race
func TestCounterRace(t *testing.T) {
	// var n int
	var n atomic.Int64
	var wg sync.WaitGroup
	for range 100 {
		// wg.Go(func() { n++ }) // DATA RACE: đọc-sửa-ghi không khoá
		wg.Go(func() { n.Add(1) })
	}
	wg.Wait()
	t.Log("n =", n.Load()) // có thể < 100
}

func TestImportAll(t *testing.T) {
	var lines []string
	for i := range 1000 { // 1000 dòng, chỉ 900 ISBN khác nhau
		lines = append(lines,
			fmt.Sprintf("%013d;Book %d;2020", i%900, i))
	}
	lines = append(lines, "hỏng", "x;y;abc") // 2 dòng lỗi
	st := NewSafeStore()
	added, bad := ImportAll(lines, 8, st)
	if added != 900 || bad != 2 || st.Len() != 900 {
		t.Fatalf("added=%d bad=%d len=%d", added, bad, st.Len())
	}
}

// go test -race -run TestImportAll ./internal/importer  -> ok
