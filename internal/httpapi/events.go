package httpapi

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/danmt-3448/golib/internal/catalog"
)

// event: phong bì sự kiện. Data giữ nguyên JSON thô, giải mã sau theo Type.
type event struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// createEvent nhận POST /events, điều phối theo type; lỗi nghiệp vụ -> 422.
func (a *API) createEvent(w http.ResponseWriter, r *http.Request) {
	var ev event
	if err := decodeJSON(w, r, &ev); err != nil {
		writeAPIError(w, err) // 415 / 400 / 413 tuỳ loại lỗi decode
		return
	}
	result, err := handleEvent(ev.Type, ev.Data)
	if err != nil {
		// loại event lạ hoặc data sai (vd ngày sai định dạng) -> 422 kèm lý do
		writeJSON(w, http.StatusUnprocessableEntity, errorBody{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"result": result})
}

// handleEvent giải mã data theo type (two-tier): mở phong bì rồi giải data đúng kiểu.
func handleEvent(typ string, data json.RawMessage) (string, error) {
	switch typ {
	case "book.created":
		var b catalog.Book
		if err := json.Unmarshal(data, &b); err != nil {
			return "", err
		}
		return "sách mới: " + b.Title, nil
	case "loan.returned":
		var p struct {
			LoanID int `json:"loan_id"`
		}
		if err := json.Unmarshal(data, &p); err != nil {
			return "", err
		}
		return fmt.Sprintf("trả phiếu %d", p.LoanID), nil
	default:
		return "", fmt.Errorf("loại event lạ: %q", typ)
	}
}
