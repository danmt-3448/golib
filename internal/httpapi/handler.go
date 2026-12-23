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
	books := h.store.List()                    // []catalog.Book, sắp theo ID
	writeJSON(w, http.StatusOK, toJSON(books)) // []bookJSON
}

func debugSlow(w http.ResponseWriter, r *http.Request) {
	time.Sleep(3 * time.Second)
	io.WriteString(w, "done")
}
