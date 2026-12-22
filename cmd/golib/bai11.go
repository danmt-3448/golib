package main

import (
	"context"
	"time"
)

func slowLookup(ctx context.Context, isbn string) (string, error) {
	select {
	case <-time.After(3 * time.Second): // giả lập dịch vụ chậm
		return "The Go Programming Language", nil
	case <-ctx.Done():
		return "", ctx.Err()
	}
}

func Bai11() {
	// now := time.Now()
	// fmt.Println("now", now) // ... +0700 +07 m=+0.000565076
	// vn, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	// usa, _ := time.LoadLocation("America/New_York")
	// if err != nil {
	// 	log.Fatal(err) // ví dụ container thiếu tzdata
	// }
	// t := time.Date(2026, time.October, 8, 9, 30, 0, 0, vn)
	// fmt.Println(t)                        // 2026-10-08 09:30:00 +0700 +07
	// fmt.Println(t.UTC())                  // 2026-10-08 02:30:00 +0000 UTC
	// fmt.Println("time usa: ", t.In(usa))  //
	// fmt.Println(t.Local())                //
	// fmt.Println(t.Weekday(), t.YearDay()) // Thursday 281
	// fmt.Println(t.Unix())                 // 1791426600

	// fmt.Println("since  Đo thời gian chạy (benchmark / profiling)", time.Since(now))

	// vn, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	// ja, _ := time.LoadLocation("Asia/Tokyo")
	// t := time.Date(2026, time.October, 8, 9, 30, 0, 0, vn)
	// t2 := time.Date(2026, time.October, 8, 9, 30, 0, 0, ja)
	// t.Format("02/01/2006 15:04")       // 08/10/2026 09:30
	// t.Format("Mon, 2 Jan 2006 3:04PM") // Thu, 8 Oct 2026 9:30AM

	// fmt.Println("vn time.DateTime ", t.Format(time.DateTime))
	// fmt.Println("vn time.RFC3339 ", t.Format(time.RFC3339))

	// fmt.Println("ja time.DateTime ", t2.Format(time.DateTime))
	// fmt.Println("ja time.RFC3339 ", t2.Format(time.RFC3339))

	// // ngày trả do thủ thư gõ: "2026-10-22"
	// a, _ := time.Parse(time.DateOnly, "2026-10-22")
	// b, _ := time.ParseInLocation(time.DateOnly, "2026-10-22", vn)
	// c, _ := time.Parse("01-02 03:04:05 2006 -07", "05-29 10:50:20 1999 +07")
	// fmt.Println(a)        // 2026-10-22 00:00:00 +0000 UTC
	// fmt.Println(b)        // 2026-10-22 00:00:00 +0700 +07
	// fmt.Println(a.Sub(b)) // 7h0m0s: hai thời điểm khác nhau!
	// fmt.Println(c)

	// _, err := time.Parse(time.DateOnly, "2026-13-01")
	// fmt.Println(err) // parsing time "2026-13-01": month out of range

	// vn, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	// due := time.Date(2026, 12, 01, 0, 0, 0, 0, vn)
	// returned := time.Date(2026, 12, 10, 0, 0, 0, 0, vn)
	// fmt.Println("catalog.LateDays", catalog.LateDays(due, returned))
	// fmt.Println("catalog.DueDate(due)", catalog.DueDate(due))

	// t := time.Date(2026, 10, 8, 9, 37, 52, 0, vn) // 09:37:52
	// fmt.Println(t.Truncate(time.Hour))            // 09:00:00   (cắt về đầu giờ)
	// fmt.Println(t.Truncate(time.Minute))          // 09:37:00   (cắt về đầu phút)
	// fmt.Println(t.Truncate(10 * time.Minute))     // 09:30:00   (cắt về bội số 10 phút)

	// ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	// defer cancel()
	// start := time.Now()
	// data, err := slowLookup(ctx, "9780134190440")
	// fmt.Println(data)
	// fmt.Println(err)
	// fmt.Println(errors.Is(err, context.DeadlineExceeded))
	// fmt.Println(time.Since(start).Round(100 * time.Millisecond))

	// fmt.Println("\n==============bai1=================")
	// vn, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	// due := time.Date(2026, 12, 01, 0, 0, 0, 0, vn)
	// returned := time.Date(2026, 12, 10, 0, 0, 0, 0, vn)
	// fmt.Println("catalog.LateDays", catalog.LateDays(due, returned))
	// fmt.Println("catalog.LateFeeFor", catalog.LateFeeFor(due, returned))

	MenuCli()
}
