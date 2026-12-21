package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/danmt-3448/golib/internal/catalog"
)

var books = []catalog.Book{
	{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
	{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Trịnh Xuân Thuận", Year: 2020, Genre: catalog.Science, Copies: 4, Available: 3},
	{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
	{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: catalog.History, Copies: 3, Available: 1},
	{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: catalog.Tech, Copies: 5, Available: 5},
}

func PrintReturned(b catalog.Book) {
	fmt.Printf("Đã trả sách: #%d %s (tác giả: %s), isbn: %s, còn %d/%d, năm: %d, thể loại: %s\n",
		b.ID, b.Title, b.Author, b.ISBN, b.Available, b.Copies, b.Year, b.Genre)
}

func PrintList(books []catalog.Book) {
	for i, b := range books {
		fmt.Printf("stt: %d, #%d %s (tác giả: %s), isbn: %s, còn %d/%d, năm: %d, thể loại: %s\n",
			i+1, b.ID, b.Title, b.Author, b.ISBN, b.Available, b.Copies, b.Year, b.Genre)
	}
}

// NewBook trả con trỏ; trả địa chỉ biến cục bộ là an toàn.
func NewBook(isbn, title string, copies int) *catalog.Book {
	return &catalog.Book{
		ISBN: isbn, Title: title,
		Copies: copies, Available: copies,
	}
}

func MenuCli() {
	fmt.Println("GoLib v0.1 ")

	sc := bufio.NewScanner(os.Stdin)
	c := catalog.NewCatalog()
	for _, b := range books {
		if err := c.Add(b); err != nil {
			fmt.Printf("Add %q lỗi: %v\n", b.Title, err)
			continue
		}
		fmt.Printf("Đã nạp: %s\n", b.Title)
	}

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
			existBooks := catalog.Filter(books, func(b catalog.Book) bool { return b.Available > 0 })
			fmt.Println("Các sách còn trên kệ:")
			PrintList(existBooks)
			fmt.Println("> ")
		case "newest":
			newListBooks := catalog.Map(books, func(b catalog.Book) int { return b.Year })
			newestBook, _ := catalog.MaxOf(newListBooks)
			fmt.Println("Sách mới nhất:", newestBook)
			fmt.Println("> ")
		case "report":
			reports := c.CountByGenre()
			for _, g := range slices.Sorted(maps.Keys(reports)) {
				fmt.Printf("%v: %d\n", catalog.GenreName(g), reports[g])
			}
			fmt.Println("> ")
		case "group":
			g := c.GroupByGenre()
			fmt.Printf("%v có %d cuốn\n", catalog.GenreName(catalog.Fiction), len(g[catalog.Fiction]))
			fmt.Println("> ")
		case "import":
			nguon := fields[1:] // các file sau chữ "import"
			if len(nguon) == 0 {
				fmt.Println("thiếu nguồn, vd: import kho-a.csv kho-b.csv kho-c.csv")
				fmt.Println("> ")
				break
			}
			batDau := time.Now()
			// nhapTuanTu(nguon)
			nhapDongThoiV2(nguon)
			fmt.Println("xong")
			fmt.Println("thời gian:", time.Since(batDau))
			fmt.Println("> ")

		case "quit":
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
			fmt.Println("> ")
		}

	}

}
