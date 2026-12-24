package httpapi

import (
	"context"
	"crypto/subtle"
	"net/http"
)

// ctxKey là kiểu riêng CHƯA export để làm khoá context — không package nào khác
// tạo được khoá trùng, tránh ghi đè/đọc nhầm giá trị.
type ctxKey int

const memberKey ctxKey = 0

// requireKey xác thực header X-API-Key; khớp thì gắn ID bạn đọc vào context rồi
// cho request đi tiếp, không khớp thì trả 401 và CHẶN (không gọi next).
func (a *API) requireKey(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got := []byte(r.Header.Get("X-API-Key"))
		for key, id := range a.keys {
			// So sánh thời gian cố định, chống timing attack (không dùng ==).
			if subtle.ConstantTimeCompare(got, []byte(key)) == 1 {
				ctx := context.WithValue(r.Context(), memberKey, id)
				next.ServeHTTP(w, r.WithContext(ctx)) // request mới mang context
				return
			}
		}
		writeError(w, http.StatusUnauthorized, "thiếu hoặc sai X-API-Key")
	})
}

// MemberID lấy ID bạn đọc mà requireKey đã gắn vào context.
// Dùng assertion 2 giá trị để không panic khi khoá không có.
func MemberID(ctx context.Context) (int, bool) {
	id, ok := ctx.Value(memberKey).(int)
	return id, ok
}
