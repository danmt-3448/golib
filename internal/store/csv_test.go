package store

import (
	"bytes"
	"strings"
	"testing"
)

// CSV hợp lệ: 2 sách, có tên chứa dấu phẩy (bọc ngoặc kép)
// Kết thúc bằng \n để round-trip
const validCSV = "id,isbn,title,author,year,genre,copies,available\n" +
	"1,9780262033848,\"Introduction to Algorithms, 3rd\",CLRS,2009,Tech,5,3\n" +
	"2,9780132350884,Clean Code,Robert Martin,2008,Tech,4,2\n"

func TestCSV_ReadValid(t *testing.T) {
	books, err := ReadBooks(strings.NewReader(validCSV))
	if err != nil {
		t.Fatalf("ReadBooks lỗi bất ngờ: %v", err)
	}
	if len(books) != 2 {
		t.Fatalf("muốn 2 sách, có %d", len(books))
	}
	// tên có dấu phẩy
	if got := books[0].Title; got != "Introduction to Algorithms, 3rd" {
		t.Errorf("Title sai: %q", got)
	}
	if books[1].Available != 2 {
		t.Errorf("Available sai: muốn 2, có %d", books[1].Available)
	}
}

func TestCSV_RoundTrip(t *testing.T) {
	// đọc rồi ghi lại phải ra đúng chuỗi ban đầu
	books, err := ReadBooks(strings.NewReader(validCSV))
	if err != nil {
		t.Fatalf("ReadBooks lỗi: %v", err)
	}
	var buf bytes.Buffer
	if err := WriteBooks(&buf, books); err != nil {
		t.Fatalf("WriteBooks lỗi: %v", err)
	}
	if got := buf.String(); got != validCSV {
		t.Errorf("round-trip lệch:\nmuốn: %q\n có: %q", validCSV, got)
	}
}

func TestCSV_ErrMissingColumn(t *testing.T) {
	// dòng 2 chỉ có 7 cột → csv.Reader báo "wrong number of fields"
	data := "id,isbn,title,author,year,genre,copies,available\n" +
		"1,9780262033848,Go,Donovan,2015,Tech,5\n"
	_, err := ReadBooks(strings.NewReader(data))
	if err == nil {
		t.Fatal("muốn lỗi thiếu cột, nhưng err == nil")
	}
	if !strings.Contains(err.Error(), "wrong number of fields") {
		t.Errorf("lỗi phải chứa \"wrong number of fields\", có: %v", err)
	}
}

func TestCSV_ErrYearNotNumber(t *testing.T) {
	// năm "abc" ở dòng 4 → lỗi parse kèm số dòng
	data := "id,isbn,title,author,year,genre,copies,available\n" +
		"1,9780262033848,Go,Donovan,2015,Tech,5,3\n" +
		"2,9780132350884,Clean Code,Martin,2008,Tech,4,2\n" +
		"3,9781234567890,Bad Year,Nobody,abc,Tech,1,1\n"
	_, err := ReadBooks(strings.NewReader(data))
	if err == nil {
		t.Fatal("muốn lỗi year, nhưng err == nil")
	}
	if !strings.Contains(err.Error(), "dòng 4") {
		t.Errorf("lỗi phải chứa \"dòng 4\", có: %v", err)
	}
}

func TestCSV_ErrBadGenre(t *testing.T) {
	// thể loại lạ "Horror" → ParseGenre báo lỗi
	data := "id,isbn,title,author,year,genre,copies,available\n" +
		"1,9780262033848,Go,Donovan,2015,Horror,5,3\n"
	_, err := ReadBooks(strings.NewReader(data))
	if err == nil {
		t.Fatal("muốn lỗi thể loại, nhưng err == nil")
	}
	if !strings.Contains(err.Error(), "thể loại không hợp lệ") {
		t.Errorf("lỗi phải chứa \"thể loại không hợp lệ\", có: %v", err)
	}
}
