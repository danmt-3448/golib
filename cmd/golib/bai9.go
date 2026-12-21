package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

func gen(lines ...string) <-chan string {
	out := make(chan string)
	go func() {
		defer close(out)
		for _, ln := range lines {
			out <- ln // chặn tới khi có người nhận
		}
	}()
	return out
}

func fetchSource(ctx context.Context, name string, d time.Duration) ([]string, error) {
	select {
	case <-time.After(d): // I/O giả lập xong
		return []string{name + "-1;Go;2015"}, nil
	case <-ctx.Done(): // bị huỷ hoặc hết hạn
		return nil, fmt.Errorf("fetch %s: %w", name, ctx.Err())
	}
}

func docMotKho(ten string) {
	fmt.Println("đang nhập", ten)
	time.Sleep(100 * time.Millisecond)
}

func nhapTuanTu(nguon []string) {
	for _, ten := range nguon {
		docMotKho(ten)
	}
}

func nhapDongThoi(nguon []string) {
	var wg sync.WaitGroup
	for _, ten := range nguon {

		wg.Go(func() {
			docMotKho(ten)
		})
	}
	wg.Wait()
}

func nhapDongThoiV2(nguon []string) {
	var wg sync.WaitGroup
	for _, ten := range nguon {
		wg.Add(1)
		go func() {
			defer wg.Done()
			docMotKho(ten)
		}()
	}
	wg.Wait()
}

func Bai9() {
	// sources := []string{"kho-a.csv", "kho-b.csv", "kho-c.csv"}
	// var wg sync.WaitGroup
	// for _, src := range sources {
	// 	wg.Go(func() { // Go 1.25+: tự Add(1) và Done()
	// 		fmt.Println("đang nhập", src)
	// 	})
	// }
	// wg.Wait() // chờ cả 3 goroutine
	// fmt.Println("xong")

	// for _, src := range sources {
	// 	wg.Add(1) // trước khi go, không đặt trong goroutine
	// 	go func() {
	// 		defer wg.Done()
	// 		fmt.Println("đang nhập", src)
	// 	}()
	// }
	// wg.Wait()

	// for ln := range gen("1;Go;2015", "2;Rust;2018") { // dừng khi out đóng
	// 	fmt.Println(ln)
	// }

	// ch := make(chan int, 2)
	// ch <- 3
	// ch <- 5                       // chưa chặn: buffer còn chỗ
	// fmt.Println(len(ch), cap(ch)) // 2 2
	// // ch <- 3 ở đây: fatal error: all goroutines are asleep - deadlock!
	// close(ch)
	// for v := range ch {
	// 	fmt.Println(v) // 1 rồi 2: dữ liệu còn trong buffer vẫn đọc được
	// }
	// v, ok := <-ch
	// fmt.Println(v, ok) // 0 false
	// // ch <- 4 ở đây: panic: send on closed channel

	// ch2 := make(chan int)
	// go func() { ch2 <- 1 }() // bên gửi chạy nền, đứng chờ
	// x := <-ch2               // main tới nhận → số 1 sang tay, x = 1
	// fmt.Println(x)

	// results := make(chan string, 1) // buffer 1: goroutine không bị kẹt
	// go func() {
	// 	time.Sleep(50 * time.Millisecond) // giả lập nguồn chậm
	// 	results <- "kho-a: 120 sách"
	// }()
	// select {
	// case r := <-results:
	// 	fmt.Println(r)
	// case <-time.After(20 * time.Millisecond):
	// 	fmt.Println("hết thời gian chờ kho-a") // nhánh này chạy
	// }

	// notify := make(chan string, 1)
	// select {
	// case msg := <-notify:
	// 	fmt.Println(msg)
	// default: // không chặn
	// 	fmt.Println("chưa có thông báo")
	// }

	// Worker pool: nhập nhiều dòng "ISBN;Title;Year" qua ImportAll.
	// var lines []string
	// for i := range 5 {
	// 	// ISBN = i%3 => chỉ 3 ISBN khác nhau => 2 dòng trùng bị loại.
	// 	lines = append(lines, fmt.Sprintf("%013d;Book %d;2020", i%3, i))

	// }
	// lines = append(lines, "hỏng", "x;y;abc") // 2 dòng lỗi => bad
	// fmt.Printf("%+v", lines)
	// imp := importer.NewSafeStore()
	// added, bad := importer.ImportAll(lines, 4, imp) // 4 worker
	// fmt.Printf("added=%d bad=%d len=%d\n", added, bad, imp.Len())

	// ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	// defer cancel()
	// _, err := fetchSource(ctx, "kho-c", 300*time.Millisecond)
	// fmt.Println(err)                                      // fetch kho-c: context deadline exceeded
	// fmt.Println(errors.Is(err, context.DeadlineExceeded)) // true

	// ctx2, cancel2 := context.WithCancel(context.Background())
	// go func() {
	// 	time.Sleep(1 * time.Millisecond)
	// 	cancel2()
	// }()
	// data, err2 := fetchSource(ctx2, "kho-c", 1*time.Millisecond)
	// fmt.Println(data)
	// fmt.Println(err2)
	// fmt.Println(errors.Is(err2, context.Canceled))

	// fmt.Println("\n==============Bài tập 1=================")
	// MenuCli()
	// fmt.Println("\n==============Bài tập 2=================")
	for ln := range gen("1;Go;2015", "2;Rust;2018") {
		fmt.Println(ln)
	}
	fmt.Println()

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	data, err := fetchSource(ctx, "kho-a", 50*time.Millisecond)
	fmt.Println("data", data)
	fmt.Println("err", err, errors.Is(err, context.DeadlineExceeded))

	data2, err2 := fetchSource(ctx, "kho-b", 300*time.Millisecond)
	fmt.Println("data2", data2)
	fmt.Println("err2", err2, errors.Is(err2, context.DeadlineExceeded))

	fmt.Println()
	notify := make(chan string, 1)
	select {
	case msg := <-notify:
		fmt.Println(msg)
	default:
		fmt.Println("chưa có thông báo")
	}
	// fmt.Println("\n==============Bài tập 3=================")
	// var lines []string
	// for i := range 1000 {
	// 	lines = append(lines,
	// 		fmt.Sprintf("%013d;Book %d;2020", i%800, i))
	// }
	// lines = append(lines, "hỏng", "x;y;abc")
	// imp := importer.NewSafeStore()
	// added, bad := importer.ImportAll(lines, 4, imp)
	// fmt.Printf("\nadded=%d bad=%d len=%d\n", added, bad, imp.Len())

}
