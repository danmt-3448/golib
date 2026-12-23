package apiclient

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/danmt-3448/golib/internal/catalog"
)

var client = &http.Client{Timeout: 5 * time.Second}

func ListBooks(baseURL string) ([]catalog.Book, error) {
	resp, err := client.Get(baseURL + "/books")
	if err != nil {
		return nil, err // lỗi mạng, timeout...
	}
	defer resp.Body.Close() // luôn đóng body khi err == nil
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET /books: %s", resp.Status)
	}
	var books []catalog.Book
	if err := json.NewDecoder(resp.Body).Decode(&books); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return books, nil
}
