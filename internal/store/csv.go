package store

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strconv"

	"github.com/danmt-3448/golib/internal/catalog"
)

// ReadBooks đọc catalog từ bất kỳ io.Reader nào (file, chuỗi, mạng)
func ReadBooks(r io.Reader) ([]catalog.Book, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = 8 // mỗi dòng đúng 8 cột
	cr.TrimLeadingSpace = true
	if _, err := cr.Read(); err != nil { // ① bỏ dòng tiêu đề
		return nil, fmt.Errorf("đọc tiêu đề: %w", err)
	}
	var books []catalog.Book
	for {
		rec, err := cr.Read() //② đọc từng dòng
		if errors.Is(err, io.EOF) {
			break // hết dữ liệu: kết thúc bình thường
		}
		if err != nil {
			return nil, err // *csv.ParseError đã có số dòng
		}
		b, err := catalog.ParseBook(rec) // ③ []string -> struct Book
		if err != nil {
			line, _ := cr.FieldPos(0) // lấy số dòng để báo lỗi
			return nil, fmt.Errorf("dòng %d: %w", line, err)
		}
		books = append(books, b)
	}
	return books, nil
}

// năm "abc" ở dòng 4 -> lỗi:
// dòng 4: cột year: strconv.Atoi: parsing "abc": invalid syntax

// WriteBooks ghi catalog ra bất kỳ io.Writer nào
func WriteBooks(w io.Writer, books []catalog.Book) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"id", "isbn", "title", "author",
		"year", "genre", "copies", "available"}) // ① ghi dòng tiêu đề
	for _, b := range books { // ② ghi từng sách
		cw.Write([]string{
			strconv.Itoa(b.ID), b.ISBN, b.Title, b.Author,
			strconv.Itoa(b.Year), b.Genre.String(),
			strconv.Itoa(b.Copies), strconv.Itoa(b.Available),
		}) // tên có dấu phẩy được tự bọc ngoặc kép
	}
	cw.Flush()        // ③ đẩy phần còn trong buffer xuống w
	return cw.Error() // ④ lỗi của mọi lần Write/Flush trước đó
}
