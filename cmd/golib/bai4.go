package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/danmt-3448/golib/internal/catalog"
)

type ListBook struct {
	ISBN      string
	Title     string
	Copies    int
	Available int
	Year      int
}

func PrintReturned(b ListBook) {
	fmt.Printf("Đã trả sách: %s, isbn: %s, còn %d/%d, năm: %d\n",
		b.Title, b.ISBN, b.Available, b.Copies, b.Year)
}

func PrintList(books []ListBook) {
	for i, b := range books {
		fmt.Printf("stt: %d, tên: %s, isbn: %s, còn %d/%d, năm: %d\n",
			i+1, b.Title, b.ISBN, b.Available, b.Copies, b.Year)
	}
}

var books = []ListBook{
	{"9786041000001", "Dế Mèn phiêu lưu ký", 2, 2, 2010},
	{"9786041000002", "Số Đỏ", 1, 0, 2000},
	{"9786041000003", "Tắt đèn", 3, 1, 1999},
	{"9786041000004", "Mất đèn", 30, 10, 1929},
}

func DemoBreakContinue() {
	fmt.Println("GoLib v0.1 ")

	sc := bufio.NewScanner(os.Stdin)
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
			PrintList(books)
			fmt.Println("> ")
		case "borrow":
			if len(fields) < 2 {
				fmt.Println("thiếu ISBN")
				break
			}
			isbn := fields[1]
			found := false
			for i := range books {
				if books[i].ISBN == isbn {
					found = true
					if books[i].Available == 0 {
						fmt.Printf("hết sách: %s\n", books[i].Title)
					} else {
						books[i].Available--
						PrintReturned(books[i])
					}
					break
				}
			}
			if !found {
				fmt.Printf("không tìm thấy: %s\n", isbn)
			}
			fmt.Println("> ")
		case "return":
			if len(fields) < 2 {
				fmt.Println("thiếu ISBN")
				break
			}
			isbn := fields[1]
			found := false
			for i := range books {
				if books[i].ISBN == isbn {
					found = true
					if books[i].Available < books[i].Copies {
						books[i].Available++
						PrintReturned(books[i])
					}
					break
				}
			}
			if !found {
				fmt.Printf("không tìm thấy: %s\n", isbn)
			}
			fmt.Println("> ")
		case "fees":
			fmt.Println("Ngày trễ | Phí (đồng)")
			for d := range 26 { // 0..25
				if d%5 != 0 {
					continue
				}
				fmt.Printf("%8d | %d\n", d, catalog.LateFee(d))
			}
			fmt.Println("> ")
		case "titles":
			existBooks := catalog.Filter(books, func(b ListBook) bool { return b.Available > 0 })
			fmt.Println("Các sách còn trên kệ:")
			PrintList(existBooks)
			fmt.Println("> ")
		case "newest":
			newListBooks := catalog.Map(books, func(b ListBook) int { return b.Year })
			newestBook, _ := catalog.MaxOf(newListBooks)
			fmt.Println("Sách mới nhất:", newestBook)
			fmt.Println("> ")
		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
			fmt.Println("> ")
		}

	}

}
