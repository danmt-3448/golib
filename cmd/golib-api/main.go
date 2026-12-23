package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/danmt-3448/golib/internal/httpapi"
	"github.com/danmt-3448/golib/internal/store"
)

func main() {
	// Bai 1

	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM) // Ctrl+C hoặc docker stop
	defer stop()

	st := store.NewMemoryStore()
	books, err := store.LoadFile("data/books.csv") // nạp từ CSV
	if err != nil {
		slog.Error("nạp CSV lỗi", "err", err)
		os.Exit(1)
	}
	for _, b := range books {
		st.Add(b) // bơm vào kho
	}

	mux := httpapi.NewMux(st) // store ĐÃ có sách
	srv := httpapi.NewServer(":8080", mux)
	if err := httpapi.Run(ctx, srv); err != nil {
		slog.Error("server dừng do lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")

}
