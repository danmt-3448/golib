package main

import (
	"fmt"

	"github.com/danmt-3448/golib/internal/catalog"
)

func demo() {
	x := 1
	defer fmt.Println("defer thấy x =", x) // x được tính ngay: 1
	x = 2
	for i := range 3 {
		defer fmt.Println("defer", i)
	}
	fmt.Println("thân hàm, x =", x)
}

func Bai8() {
	// books := []*catalog.Book{
	// 	{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
	// 	{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Trịnh Xuân Thuận", Year: 2020, Genre: catalog.Science, Copies: 4, Available: 3},
	// 	{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
	// 	{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: catalog.History, Copies: 3, Available: 1},
	// 	{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: catalog.Tech, Copies: 5, Available: 5},
	// }
	// lib := catalog.NewLibrary(books...)

	// if _, err := ParseYear("19x5"); err != nil {
	// 	fmt.Println(err)
	// }
	// // parse year "19x5": strconv.Atoi: parsing "19x5": invalid syntax
	// _, err := ParseYear("3000")
	// fmt.Println(err) // parse year: 3000 out of range

	// _, err2 := ParseYear("2000")
	// fmt.Println(err2)

	// for range catalog.MaxLoans { // member 7 mượn đủ MaxLoans cuốn trước
	// 	lib.Borrow(2, 7)
	// }

	// err := lib.Borrow(2, 7) // giờ loans[7]=3 >= MaxLoans -> loan limit reached
	// e1 := fmt.Errorf("cli: %w", err)
	// e2 := fmt.Errorf("cli: %v", err)
	// fmt.Println("e1", errors.Is(e1, catalog.ErrLimitReached)) // true
	// fmt.Println("e2", errors.Is(e2, catalog.ErrLimitReached)) // false
	// fmt.Println(errors.Unwrap(e1) == err)                     // true
	// fmt.Println(errors.Unwrap(e2))                            // <nil>

	// both := fmt.Errorf("import: %w; %w", catalog.ErrNotFound, catalog.ErrNoCopies)
	// fmt.Println("both: ", both)                       // import: not found; no copies available
	// fmt.Println(errors.Is(both, catalog.ErrNoCopies)) // true
	// fmt.Println(errors.Unwrap(both))                  // <nil> (cây, không phải chuỗi)

	// Cách cổ điển (Go 1.13+)
	// var ve *ValidationError
	// if errors.As(err, &ve) {
	// 	fmt.Println("trường sai đầu tiên:", ve.Field)
	// }

	// Go 1.26+: generic, biến chỉ sống trong khối if
	// if ve, ok := errors.AsType[*ValidationError](err); ok {
	// 	fmt.Println("trường sai đầu tiên:", ve.Field)
	// }

	// demo()
	// newBook := catalog.ParseLine("123")
	// fmt.Println("newBook", newBook)

	// _, err := catalog.SafeParse("9786041234567")
	// fmt.Println(err)
	// parse "9786041234567": panic: runtime error:
	//
	//	index out of range [1] with length 1

	// err := lib.Borrow(99, 7)                         // sách 99, bạn đọc 7
	// fmt.Println(err)                                 // borrow book 99: not found
	// fmt.Println(errors.Is(err, catalog.ErrNotFound)) // true

	// switch {
	// case errors.Is(err, catalog.ErrNotFound):
	// 	fmt.Println("Không tìm thấy sách") // HTTP 404
	// case errors.Is(err, catalog.ErrNoCopies),
	// 	errors.Is(err, catalog.ErrLimitReached):
	// 	fmt.Println("Không thể mượn:", err) // HTTP 409
	// case err != nil:
	// 	fmt.Println("Lỗi hệ thống:", err) // HTTP 500
	// }

	// Bai Tap 1
	// catalog.MenuCli()

	// Bai Tap 2
	// err := catalog.Book{ISBN: "123", Copies: 1, Available: 2}.Validate()
	// fmt.Println("err", err)
	// if ve, ok := errors.AsType[*catalog.ValidationError](err); ok {
	// 	fmt.Println("trường sai đầu tiên:", ve.Field)
	// }

	// ok := catalog.Book{ISBN: "9786041234567", Title: "Go",
	// 	Copies: 1, Available: 1}.Validate() == nil
	// fmt.Println("\nok", ok) // true

	// Bai Tap 3
	// fmt.Println(catalog.ParseLine("123"))
	listStrings := []string{
		"9786041234567;Go",
		"bad-line",
		"9786049876543;Rust",
	}
	var success int
	var fail int
	for _, s := range listStrings {
		if _, err := catalog.SafeParse(s); err == nil {
			success++
		} else {
			fail++
		}
	}
	fmt.Printf(
		"Số line thành công: %d, số line fail: %d", success, fail,
	)

}
