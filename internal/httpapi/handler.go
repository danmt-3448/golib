package httpapi

import (
	"io"
	"net/http"
	"time"

	"github.com/danmt-3448/golib/internal/store"
)

// booksHandler là kiểu tự định nghĩa thoả http.Handler
type bookHandler struct {
	store store.Store
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	io.WriteString(w, `{"status":"ok"}`)
}

func (h bookHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	books, err := h.store.ListBooks(r.Context()) // []catalog.Book, sắp theo ID
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal error")
		return
	}
	writeJSON(w, http.StatusOK, toJSON(books)) // []bookJSON
}

func debugSlow(w http.ResponseWriter, r *http.Request) {
	time.Sleep(3 * time.Second)
	io.WriteString(w, "done")
}
