package httpapi

import (
	"encoding/json"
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

// writeJSON: marshal TRƯỚC rồi mới ghi — nếu marshal lỗi vẫn kịp trả 500
// (json.NewEncoder.Encode gửi status rồi mới lỗi thì không sửa được nữa).
func writeJSON(w http.ResponseWriter, status int, v any) {
	data, err := json.Marshal(v)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"internal error"}` + "\n"))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(append(data, '\n'))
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
