package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
)

const maxBody = 1 << 20 // 1 MiB

// apiError gói sẵn HTTP status + thông điệp để trả cho client.
type apiError struct {
	Status int
	Msg    string
}

func (e *apiError) Error() string { return e.Msg }

// errorBody: dạng JSON lỗi thống nhất {"error":"...","fields":{...}}.
type errorBody struct {
	Error  string            `json:"error"`
	Fields map[string]string `json:"fields,omitempty"`
}

// decodeJSON đọc đúng một giá trị JSON từ body, có 4 lớp phòng thủ:
// kiểm Content-Type, giới hạn kích thước, cấm field lạ, và bảo đảm chỉ 1 JSON.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mt != "application/json" {
		return &apiError{http.StatusUnsupportedMediaType,
			"Content-Type phải là application/json"}
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return badJSON(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return &apiError{http.StatusBadRequest,
			"body chỉ được chứa một đối tượng JSON"}
	}
	return nil
}

// badJSON dịch lỗi kỹ thuật của decoder thành apiError + status phù hợp.
// Phân loại bằng errors.As/Is, không so chuỗi (Go 1.27 đổi câu chữ lỗi).
func badJSON(err error) *apiError {
	var syn *json.SyntaxError
	var typ *json.UnmarshalTypeError
	var big *http.MaxBytesError
	switch {
	case errors.As(err, &big):
		return &apiError{http.StatusRequestEntityTooLarge,
			fmt.Sprintf("body vượt quá %d byte", big.Limit)}
	case errors.As(err, &syn):
		return &apiError{http.StatusBadRequest,
			fmt.Sprintf("JSON sai cú pháp ở byte %d", syn.Offset)}
	case errors.As(err, &typ):
		return &apiError{http.StatusBadRequest,
			fmt.Sprintf("trường %q sai kiểu dữ liệu", typ.Field)}
	case errors.Is(err, io.EOF):
		return &apiError{http.StatusBadRequest, "body rỗng"}
	default: // khoá lạ, JSON bị cắt, lỗi từ UnmarshalJSON...
		return &apiError{http.StatusBadRequest,
			"JSON không hợp lệ: " + err.Error()}
	}
}

// writeAPIError: apiError -> status của nó; lỗi khác -> 500.
func writeAPIError(w http.ResponseWriter, err error) {
	var ae *apiError
	if errors.As(err, &ae) {
		writeError(w, ae.Status, ae.Msg)
		return
	}
	writeError(w, http.StatusInternalServerError, "internal error")
}
