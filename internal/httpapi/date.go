package httpapi

import (
	"encoding/json"
	"fmt"
	"time"
)

// Date: ngày không có giờ, JSON dạng "2026-10-22" (time.DateOnly).
type Date time.Time

// MarshalJSON: receiver giá trị -> cả Date lẫn *Date đều marshal được.
// Marshal một string nên KHÔNG đệ quy (không gọi lại MarshalJSON của Date).
func (d Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(time.Time(d).Format(time.DateOnly))
}

// UnmarshalJSON: receiver con trỏ vì phải sửa giá trị gốc; b là JSON thô (có dấu nháy).
func (d *Date) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err != nil {
		return fmt.Errorf("ngày phải là chuỗi: %w", err)
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return fmt.Errorf("ngày phải có dạng YYYY-MM-DD: %w", err)
	}
	*d = Date(t)
	return nil
}
