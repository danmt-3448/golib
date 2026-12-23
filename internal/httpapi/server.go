package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"
)

func NewServer(addr string, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           h,
		ReadHeaderTimeout: 5 * time.Second,  // chống Slowloris
		ReadTimeout:       10 * time.Second, // đọc cả header + body
		WriteTimeout:      15 * time.Second, // tới khi ghi xong response
		IdleTimeout:       60 * time.Second, // giữ kết nối keep-alive
		MaxHeaderBytes:    1 << 20,          // 1 MB
	}
}

// Run chạy srv tới khi ctx bị huỷ rồi tắt êm trong tối đa 10 giây
func Run(ctx context.Context, srv *http.Server) error {
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()

	select {
	case err := <-errCh:
		return err // ví dụ: bind: address already in use
	case <-ctx.Done():
	}
	shCtx, cancel := context.WithTimeout(context.Background(),
		10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shCtx); err != nil {
		return err // hết 10 giây mà request vẫn chưa xong
	}
	if err := <-errCh; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
