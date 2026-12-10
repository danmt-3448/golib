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
}

func DemoBreakContinue() {

	fmt.Println("GoLib v0.1 ")
	books := []ListBook{{"9786041000001", "Dế Mèn phiêu lưu ký", 2, 2}, {"9786041000002", "Số Đỏ", 1, 0}, {"9786041000003", "Tắt đèn", 3, 1}}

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
			for i, b := range books {
				fmt.Printf("stt: %d, tên: %s, isbn: %s, còn %d/%d\n",
					i+1,
					b.Title,
					b.ISBN,
					b.Available,
					b.Copies)
			}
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
						fmt.Printf("Đã mượn sách: %s, isbn: %s, còn %d/%d\n",
							books[i].Title,
							books[i].ISBN,
							books[i].Available,
							books[i].Copies)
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
						fmt.Printf("Đã trả sách: %s, isbn: %s, còn %d/%d\n",
							books[i].Title,
							books[i].ISBN,
							books[i].Available,
							books[i].Copies)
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
		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
			fmt.Println("> ")
		}

	}

}
