package catalog

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// seedBooks trả danh sách sách ban đầu để nạp vào Library (một nguồn duy nhất).
func seedBooks() []*Book {
	return []*Book{
		{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: Fiction, Copies: 2, Available: 2},
		{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Trịnh Xuân Thuận", Year: 2020, Genre: Science, Copies: 4, Available: 3},
		{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: Fiction, Copies: 1, Available: 0},
		{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: History, Copies: 3, Available: 1},
		{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: Tech, Copies: 5, Available: 5},
	}
}

// printBook in một cuốn sách; stt > 0 thì in kèm số thứ tự.
func printBook(stt int, b *Book) {
	if stt > 0 {
		fmt.Printf("stt: %d, ", stt)
	}
	fmt.Printf("#%d %s (tác giả: %s), isbn: %s, còn %d/%d, năm: %d, thể loại: %s\n",
		b.ID, b.Title, b.Author, b.ISBN, b.Available, b.Copies, b.Year, b.Genre)
}

func MenuCli() {
	sc := bufio.NewScanner(os.Stdin)
	lib := NewLibrary(seedBooks()...) // MỘT nguồn dữ liệu duy nhất
	fmt.Println("> ")
loop:
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) == 0 {
			fmt.Println("> ")
			continue
		}

		switch cmd := fields[0]; cmd {
		case "list":
			for i, b := range lib.List() {
				printBook(i+1, b)
			}
			fmt.Println("> ")

		case "borrow":
			if len(fields) < 3 {
				fmt.Println("dùng: borrow <bookID> <memberID>")
				fmt.Println("> ")
				break
			}
			id, err1 := strconv.Atoi(fields[1])
			memberID, err2 := strconv.Atoi(fields[2])
			switch {
			case err1 != nil:
				fmt.Println("bookID phải là số")
			case err2 != nil:
				fmt.Println("memberID phải là số")
			default:
				switch err := lib.Borrow(id, memberID); {
				case errors.Is(err, ErrNotFound):
					fmt.Println("Không tìm thấy sách")
				case errors.Is(err, ErrNoCopies):
					fmt.Println("Sách đã hết bản")
				case errors.Is(err, ErrLimitReached):
					fmt.Println("Bạn đã mượn quá số lượng cho phép")
				case err != nil:
					fmt.Println("Lỗi hệ thống:", err)
				default:
					fmt.Println("Mượn thành công")
				}
			}
			fmt.Println("> ")

		case "return":
			if len(fields) < 3 {
				fmt.Println("dùng: return <bookID> <memberID>")
				fmt.Println("> ")
				break
			}
			id, err1 := strconv.Atoi(fields[1])
			memberID, err2 := strconv.Atoi(fields[2])
			switch {
			case err1 != nil:
				fmt.Println("bookID phải là số")
			case err2 != nil:
				fmt.Println("memberID phải là số")
			default:
				switch e := lib.Return(id, memberID); {
				case errors.Is(e, ErrNotFound):
					fmt.Println("Không tìm thấy sách")
				case errors.Is(e, ErrNotBorrowed):
					fmt.Println("Sách này đang không được mượn")
				case e != nil:
					fmt.Println("Lỗi hệ thống:", e)
				default:
					fmt.Println("Đã trả sách")
				}
			}
			fmt.Println("> ")

		case "quit":
			break loop

		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
			fmt.Println("> ")
		}
	}
}
