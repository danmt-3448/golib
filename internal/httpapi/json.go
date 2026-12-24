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

// oneJSON: shape JSON cho một cuốn sách
func oneJSON(b catalog.Book) bookJSON {
	return bookJSON{ID: b.ID, Title: b.Title, Author: b.Author, Available: b.Available}
}

func toJSON(books []catalog.Book) []bookJSON {
	out := make([]bookJSON, len(books))
	for i, b := range books {
		out[i] = oneJSON(b)
	}
	return out
}

// writeError: trả lỗi dạng {"error": "..."} với mã status
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
