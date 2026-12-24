package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/danmt-3448/golib/internal/catalog"
	"github.com/danmt-3448/golib/internal/httpapi"
	"github.com/danmt-3448/golib/internal/store"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(),
		os.Interrupt, syscall.SIGTERM) // Ctrl+C hoặc docker stop
	defer stop()

	st := store.NewMemoryStore()
	seed(st) // nạp sẵn 3 sách ID 1-3

	// Bảng API key -> ID bạn đọc (bài tập: hằng; thực tế đọc từ biến môi trường).
	keys := map[string]int{"k-alice": 1, "k-bob": 2}
	api := httpapi.New(st, slog.Default(), keys)
	srv := httpapi.NewServer(":8080", api.Routes())

	slog.Info("server chạy", "addr", ":8080")
	if err := httpapi.Run(ctx, srv); err != nil {
		slog.Error("server dừng do lỗi", "err", err)
		os.Exit(1)
	}
	slog.Info("đã tắt êm")

	// bài 13 - 1 run
	// curl -i localhost:8080/health
	// curl -i localhost:8080/books
	// curl -i localhost:8080/books/1
	// curl -i localhost:8080/books/abc    curl -i localhost:8080/books/99
	// curl -i -X DELETE localhost:8080/books/1
	// curl -i -X POST localhost:8080/books -d '{"ISBN":"9780000000001"}'

	// bài 13 - 2 run
	// curl -i localhost:8080/debug/panic
	// curl localhost:8080/health

	// bài 13 - 3 run (apikey + loan limit)
	// curl -i -X POST localhost:8080/loans -d '{"book_id":1}'                               # 401 thiếu key
	// curl -i -X POST localhost:8080/loans -H "X-API-Key: k-alice" -d '{"book_id":1}'       # 201 MemberID:1
	// curl -X POST localhost:8080/loans -H "X-API-Key: k-alice" -d '{"book_id":2}'          # lặp tới khi 409 loan limit reached
	// curl -i -X POST localhost:8080/loans -H "X-API-Key: sai" -d '{"book_id":1}'           # 401 key sai
	// curl -i localhost:8080/books                                                          # 200 (GET không cần key)

	// bài 14 - run (POST /books đọc JSON chặt chẽ — không cần key)
	// 1) hợp lệ -> 201 + Location: /books/N
	// curl -i -X POST localhost:8080/books -H "Content-Type: application/json" -d '{"isbn":"9780134190440","title":"Go","copies":1}'
	// 2) thiếu Content-Type -> 415
	// curl -i -X POST localhost:8080/books -d '{"isbn":"9780134190440","title":"Go","copies":1}'
	// 3) sai cú pháp -> 400 "JSON sai cú pháp ở byte 13"
	// curl -i -X POST localhost:8080/books -H "Content-Type: application/json" -d '{"isbn":"1",}'
	// 4) field lạ -> 400 unknown field "id"
	// curl -i -X POST localhost:8080/books -H "Content-Type: application/json" -d '{"isbn":"9780134190440","title":"Go","copies":1,"id":5}'
	// 5) vi phạm quy tắc -> 422 + fields{isbn,title,copies}
	// curl -i -X POST localhost:8080/books -H "Content-Type: application/json" -d '{"isbn":"123","title":" ","copies":0}'
	// 6) body 2 MiB -> 413
	// python3 -c "open('/tmp/big.json','w').write('{\"isbn\":\"9780134190440\",\"title\":\"'+'a'*2097152+'\"}')" && curl -i -X POST localhost:8080/books -H "Content-Type: application/json" --data-binary @/tmp/big.json

	// bài 14 - 3 run (Date hạn trả + phong bì sự kiện)
	// curl -i -X POST localhost:8080/loans -H "Content-Type: application/json" -H "X-API-Key: k-alice" -d '{"book_id":1}'
	// curl -i -X POST localhost:8080/events -H "Content-Type: application/json" -d '{"type":"loan.returned","data":{"loan_id":42}}'
	// curl -i -X POST localhost:8080/events -H "Content-Type: application/json" -d '{"type":"book.created","data":{"title":"Go"}}'
	// curl -i -X POST localhost:8080/events -H "Content-Type: application/json" -d '{"type":"x","data":{}}'
}

// seed nạp sẵn 3 cuốn sách (ID 1-3). ISBN khác 9780000000001 để POST demo tạo được ID 4.
func seed(st *store.MemberStore) {
	books := []catalog.Book{
		{ISBN: "9781111111111", Title: "The Go Programming Language", Author: "Donovan & Kernighan", Copies: 3, Available: 3},
		{ISBN: "9782222222222", Title: "Go in Action", Author: "Kennedy", Copies: 2, Available: 2},
		{ISBN: "9783333333333", Title: "Concurrency in Go", Author: "Cox-Buday", Copies: 1, Available: 1},
	}
	for _, b := range books {
		st.Add(b) // Add gán ID tăng dần 1,2,3
	}
}
