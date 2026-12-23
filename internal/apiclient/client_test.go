package apiclient

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/danmt-3448/golib/internal/httpapi"
	"github.com/danmt-3448/golib/internal/store"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder() // ResponseWriter ghi vào bộ nhớ
	httpapi.NewMux(store.NewMemoryStore()).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if got := rec.Body.String(); got != `{"status":"ok"}` {
		t.Errorf("body = %s", got)
	}
}

func TestBooksOverNetwork(t *testing.T) {
	srv := httptest.NewServer(httpapi.NewMux(store.NewMemoryStore()))
	defer srv.Close()
	resp, err := srv.Client().Get(srv.URL + "/books")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q", ct)
	}
}
