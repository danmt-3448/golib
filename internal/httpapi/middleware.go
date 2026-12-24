package httpapi

import (
	"net/http"
	"time"
)

// Middleware: một Handler bọc Handler khác. Nhận handler "bên trong", trả handler mới.
type Middleware func(http.Handler) http.Handler

// Chain(h, m1, m2) = m1(m2(h)): m1 là lớp ngoài cùng, chạy phần "trước" đầu tiên.
func Chain(h http.Handler, mws ...Middleware) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- { // lặp NGƯỢC để m1 bọc ngoài cùng
		h = mws[i](h)
	}
	return h
}

// statusRecorder bọc ResponseWriter để ghi lại status code handler đã trả.
type statusRecorder struct {
	http.ResponseWriter     // nhúng: thừa kế Write, Header... của writer gốc
	status              int // mặc định 200 nếu handler chỉ Write mà không WriteHeader
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code                  // bắt lại giá trị cho middleware đọc
	r.ResponseWriter.WriteHeader(code) // rồi chuyển tiếp cho writer gốc
}

// Unwrap cho http.ResponseController tìm lại writer gốc (Flush, deadline...).
func (r *statusRecorder) Unwrap() http.ResponseWriter {
	return r.ResponseWriter
}

// logging ghi method, path, status, duration của mỗi request bằng slog.
func (a *API) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r) // gọi lớp bên trong, truyền recorder thay cho w
		a.log.Info("request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", rec.status, // đọc được status nhờ recorder
			"duration", time.Since(start))
	})
}

// recoverer bắt panic của handler, ghi log và trả 500 JSON thay vì sập kết nối.
func (a *API) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			v := recover()
			if v == nil {
				return // không panic
			}
			if v == http.ErrAbortHandler {
				panic(v) // panic "cố ý" — để server tự huỷ response như thiết kế
			}
			a.log.Error("panic", "value", v, "path", r.URL.Path)
			writeError(w, http.StatusInternalServerError, "internal error")
		}()
		next.ServeHTTP(w, r)
	})
}
