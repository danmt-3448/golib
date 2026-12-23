package httpapi

import (
	"net/http"

	"github.com/danmt-3448/golib/internal/store"
)

func NewMux(s store.Store) *http.ServeMux {
	mux := http.NewServeMux() // mux riêng, không dùng DefaultServeMux
	mux.HandleFunc("GET /health", health)
	mux.Handle("GET /books", bookHandler{store: s})
	mux.HandleFunc("GET /debug/slow", debugSlow)
	return mux
}
