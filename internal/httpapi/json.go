package httpapi

import (
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/danmt-3448/golib/internal/catalog"
)

// bookJSON: shape của 1 cuốn sách khi trả ra JSON
type bookJSON struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Author    string `json:"author"`
	Available int    `json:"available"`
}

// writeJSON: helper dùng chung cho mọi handler (bài 13, 14 dùng lại)
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("ghi JSON", "err", err)
	}
}

func toJSON(books []catalog.Book) []bookJSON {
	out := make([]bookJSON, len(books))
	for i, b := range books {
		out[i] = bookJSON{ID: b.ID, Title: b.Title, Author: b.Author, Available: b.Available}
	}
	return out
}
