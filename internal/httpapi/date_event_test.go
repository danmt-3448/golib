package httpapi

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestDateMarshal(t *testing.T) {
	ict := time.FixedZone("ICT", 7*3600)
	d := Date(time.Date(2026, 10, 22, 9, 30, 0, 0, ict)) // giờ bị cắt
	got, err := json.Marshal(d)
	if err != nil {
		t.Fatalf("marshal lỗi: %v", err)
	}
	if string(got) != `"2026-10-22"` {
		t.Errorf("due date: got %s, want %q", got, "2026-10-22")
	}
}

func TestDateUnmarshalBadFormat(t *testing.T) {
	var l LoanJSON
	err := json.Unmarshal([]byte(`{"due_at":"22/10/2026"}`), &l)
	if err == nil {
		t.Fatal("ngày sai định dạng phải trả lỗi")
	}
	if !strings.Contains(err.Error(), "YYYY-MM-DD") {
		t.Errorf("lỗi phải nhắc định dạng YYYY-MM-DD, got: %v", err)
	}
}

func TestHandleEvent(t *testing.T) {
	// loan.returned -> "trả phiếu 42"
	got, err := handleEvent("loan.returned", json.RawMessage(`{"loan_id":42}`))
	if err != nil || got != "trả phiếu 42" {
		t.Fatalf("loan.returned: got %q, err %v", got, err)
	}
	// book.created -> "sách mới: X"
	got, err = handleEvent("book.created", json.RawMessage(`{"title":"Go"}`))
	if err != nil || got != "sách mới: Go" {
		t.Fatalf("book.created: got %q, err %v", got, err)
	}
	// loại lạ -> lỗi chứa tên loại
	if _, err := handleEvent("x", json.RawMessage(`{}`)); err == nil ||
		!strings.Contains(err.Error(), "loại event lạ") {
		t.Errorf("event lạ phải báo lỗi rõ ràng, got: %v", err)
	}
}
