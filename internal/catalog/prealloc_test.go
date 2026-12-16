package catalog

import (
	"fmt"
	"testing"
)

// benchBooks: 1000 sách dựng sẵn để đo benchmark.
var benchBooks = makeBenchBooks(1000)

func makeBenchBooks(n int) []Book {
	books := make([]Book, n)
	for i := range books {
		books[i] = Book{
			ISBN:  fmt.Sprintf("%013d", i),
			Title: fmt.Sprintf("Book %d", i),
		}
	}
	return books
}

func BenchmarkTitlesGrow(b *testing.B) {
	for b.Loop() { // Go 1.24+: thay cho for i := 0; i < b.N; i++
		TitlesGrow(benchBooks)
	}
}

func BenchmarkTitlesPrealloc(b *testing.B) {
	for b.Loop() {
		TitlesPrealloc(benchBooks)
	}
}

func BenchmarkISBN(b *testing.B) {
	for b.Loop() {
		IndexByISBN(benchBooks)
	}
}

func BenchmarkISBNPos(b *testing.B) {
	for b.Loop() {
		IndexByISBNPos(benchBooks)
	}
}
