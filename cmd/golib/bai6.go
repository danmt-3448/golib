package main

import (
	"fmt"
	"slices"

	"github.com/danmt-3448/golib/internal/catalog"
)

func Bai6() {
	c := catalog.NewCatalog()

	books := []catalog.Book{
		{ID: 1, ISBN: "1111111111111", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 3, Available: 3},
		{ID: 2, ISBN: "2222222222222", Title: "Số đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 2, Available: 2},
		{ID: 3, ISBN: "3333333333333", Title: "Clean Code", Author: "Robert Martin", Year: 2008, Genre: catalog.Tech, Copies: 5, Available: 5},
		{ID: 4, ISBN: "4444444444444", Title: "Sapiens", Author: "Yuval Noah Harari", Year: 2011, Genre: catalog.History, Copies: 4, Available: 4},
		{ID: 5, ISBN: "5555555555555", Title: "A Brief History of Time", Author: "Stephen Hawking", Year: 1988, Genre: catalog.Science, Copies: 2, Available: 2},
	}
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Printf("Add %q lỗi: %v\n", b.Title, err)
			continue
		}
		fmt.Printf("Đã nạp: %s\n", b.Title)
	}

	// dup := catalog.Book{ID: 6, ISBN: "3333333333333", Title: "Clean Code (bản 2)", Copies: 1, Available: 1}
	// fmt.Printf("\nThêm trùng ISBN %s -> %v\n", dup.ISBN, c.Add(dup))

	// fmt.Printf("Xoá ISBN 2222222222222 -> %v\n", c.Remove("2222222222222"))

	// fmt.Printf("Xoá ISBN 9999999999999 -> %v\n", c.Remove("9999999999999"))

	// if b, ok := c.Find("5555555555555"); ok {
	// 	fmt.Printf("\nTìm thấy: %+v\n", b)
	// } else {
	// 	fmt.Println("\nKhông tìm thấy sách thứ 5")
	// }

	// 	Bài 3 — Sắp xếp, tìm kiếm và so sánh struct
	// (a) viết SortedByYear() []Book trả bản sao sắp xếp năm giảm dần, cùng năm thì theo tên tăng dần (slices.SortFunc, cmp.Compare, cmp.Or);
	// (b) viết ByAuthor(name string) []Book trả slice rỗng (không nil) khi không có kết quả;
	// (c) dùng struct ẩn danh làm bảng test và so sánh Book bằng == trong test;
	// (d) kiểm tra thứ tự gốc của catalog không đổi sau khi gọi SortedByYear.
	// Yêu cầu kiểm chứng
	// go test -v ./internal/catalog PASS; với 5 sách mẫu, tên sách theo SortedByYear() là [Go Vũ trụ Dế Mèn phiêu lưu ký Số Đỏ Đại Việt sử ký], còn thứ tự gốc vẫn bắt đầu bằng "Dế Mèn phiêu lưu ký"; ByAuthor("không có") có len 0 và khác nil; go vet ./... sạch.

	// fmt.Printf("\nSortedByYear: %+v\n\n", c.SortedByYear())
	// fmt.Printf("books gốc:%+v\n\n", books)

	// fmt.Printf("ByAuthor: %+v\n", c.ByAuthor("Tô Hoài"))
	// fmt.Printf("ByAuthor []: %+v\n", c.ByAuthor("Tô Hoài 2"))

	ids := []int{1, 2, 3, 4}
	head := ids[:2]
	ids = slices.Delete(ids, 0, 1) // Go 1.22+: xoá ô thừa ở cuối về 0
	fmt.Println(ids, head)         // [2 3 4] [2 3]
	full := ids
	fmt.Println(full) // [2 3 4 0]

	full2 := slices.Clone(ids)
	fmt.Println(full2)
}
