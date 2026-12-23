package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/danmt-3448/golib/internal/apiclient"
	"github.com/danmt-3448/golib/internal/catalog"
	"github.com/danmt-3448/golib/internal/store"
)

const booksPath = "data/books.csv"

var books = []catalog.Book{
	{ID: 1, ISBN: "9786041000001", Title: "Dế Mèn phiêu lưu ký", Author: "Tô Hoài", Year: 1941, Genre: catalog.Fiction, Copies: 2, Available: 2},
	{ID: 2, ISBN: "9786041000002", Title: "Vũ trụ", Author: "Trịnh Xuân Thuận", Year: 2020, Genre: catalog.Science, Copies: 4, Available: 3},
	{ID: 3, ISBN: "9786041000003", Title: "Số Đỏ", Author: "Vũ Trọng Phụng", Year: 1936, Genre: catalog.Fiction, Copies: 1, Available: 0},
	{ID: 4, ISBN: "9786041000004", Title: "Đại Việt sử ký", Author: "Lê Văn Hưu", Year: 1479, Genre: catalog.History, Copies: 3, Available: 1},
	{ID: 5, ISBN: "9786041000005", Title: "Go", Author: "Alan Donovan", Year: 2023, Genre: catalog.Tech, Copies: 5, Available: 5},
}

// loans: danh sách phiếu mượn trong cli
var loans []catalog.Loan

// dayFmt/dateTimeFmt
const (
	dayFmt      = "02/01/2006"
	dateTimeFmt = "02/01/2006 15:04"
)

// parseWhen đọc cờ --date YYYY-MM-DD trong args; không có cờ thì trả time.Now().
// Ngày gõ CLI hiểu theo giờ VN (ParseInLocation), không để rơi về UTC.
func parseWhen(args []string) (time.Time, error) {
	for i, a := range args {
		if a == "--date" {
			if i+1 >= len(args) {
				return time.Time{}, fmt.Errorf("thiếu giá trị sau --date")
			}
			return time.ParseInLocation(time.DateOnly, args[i+1], catalog.VN)
		}
	}
	return time.Now(), nil
}

// findBook trả chỉ số sách theo ID, -1 nếu không có.
func findBook(id int) int {
	for i := range books {
		if books[i].ID == id {
			return i
		}
	}
	return -1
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

// nextBookID trả ID kế tiếp = ID lớn nhất hiện có + 1.
func nextBookID(books []catalog.Book) int {
	max := 0
	for _, b := range books {
		if b.ID > max {
			max = b.ID
		}
	}
	return max + 1
}

// buildBook dựng Book từ args: <isbn> <year> <genre> <copies> <title...>
func buildBook(args []string) (catalog.Book, error) {
	if len(args) < 5 {
		return catalog.Book{}, fmt.Errorf("cần đủ isbn, year, genre, copies, title")
	}
	year, err := strconv.Atoi(args[1])
	if err != nil {
		return catalog.Book{}, fmt.Errorf("year phải là số: %q", args[1])
	}
	genre, err := catalog.ParseGenre(args[2])
	if err != nil {
		return catalog.Book{}, err
	}
	copies, err := strconv.Atoi(args[3])
	if err != nil {
		return catalog.Book{}, fmt.Errorf("copies phải là số: %q", args[3])
	}
	title := strings.Join(args[4:], " ") // phần còn lại là tên sách
	return catalog.Book{
		ISBN:      args[0],
		Title:     title,
		Year:      year,
		Genre:     genre,
		Copies:    copies,
		Available: copies, // sách mới: còn nguyên trên kệ
	}, nil
}

// printHelp in danh sách lệnh của CLI.
func printHelp() {
	fmt.Println("Các lệnh:")
	fmt.Println("  list                                  - liệt kê catalog")
	fmt.Println("  add <isbn> <year> <genre> <copies> <title...>  - thêm sách")
	fmt.Println("  borrow <id> [--date YYYY-MM-DD]       - mượn 1 bản (không cờ -> hôm nay)")
	fmt.Println("  return <id> [--date YYYY-MM-DD]       - trả 1 bản, tính phí trễ")
	fmt.Println("  overdue                               - phiếu chưa trả đã quá hạn + số ngày trễ")
	fmt.Println("  import <thư-mục>                      - nhập .csv trong thư mục, sao lưu")
	fmt.Println("  report                                - in theo thể loại + ghi data/report.txt")
	fmt.Println("  titles                                - sách còn trên kệ")
	fmt.Println("  newest                                - năm mới nhất")
	fmt.Println("  fees [<mượn YYYY-MM-DD> <trả YYYY-MM-DD>]                   - bảng phí, hoặc phí 1 phiếu theo ngày")
	fmt.Println("  remote-list [--api <domain>]          - in danh sách sách lấy từ server")
	fmt.Println("  group                                 - đếm theo nhóm thể loại")
	fmt.Println("  help                                  - danh sách lệnh")
	fmt.Println("  quit                                  - lưu file và thoát")
}

func MenuCli() {
	fmt.Println("GoLib v0.1 — gõ 'help' để xem lệnh")

	sc := bufio.NewScanner(os.Stdin)
	os.MkdirAll("data", 0o755) // chắc chắn có thư mục để lưu/ghi report

	// nạp catalog từ file lúc khởi động; chưa có file thì giữ seed mặc định
	if loaded, err := store.LoadFile(booksPath); err != nil {
		fmt.Println("nạp file lỗi:", err)
	} else if len(loaded) > 0 {
		books = loaded
	}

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
		case "help":
			printHelp()
			fmt.Println("> ")
		case "list":
			PrintList(books)
			fmt.Println("> ")
		case "add":
			// add <isbn> <year> <genre> <copies> <title...>
			//	add 9786041111111 2024 Tech 3 Lập trình Go thực chiến
			//  add 9786041222222 2021 Science 5 Lược sử thời gian
			//  add 9786041333333 1943 Fiction 2 Nhà giả kim
			//  add 9786041444444 1479 History 4 Đại Việt sử ký toàn thư
			b, err := buildBook(fields[1:])
			if err != nil {
				fmt.Println("add lỗi:", err)
				fmt.Println("dùng: add <isbn> <year> <genre> <copies> <title...>")
			} else {
				b.ID = nextBookID(books)
				books = append(books, b)
				fmt.Printf("đã thêm: %s\n", b)
			}
			fmt.Println("> ")
		case "borrow":
			// borrow <id> [--date YYYY-MM-DD]
			if len(fields) < 2 {
				fmt.Println("dùng: borrow <id> [--date YYYY-MM-DD]")
				fmt.Println("> ")
				break
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Println("id phải là số:", fields[1])
				fmt.Println("> ")
				break
			}
			when, err := parseWhen(fields[2:]) // parse trước; lỗi -> không đổi dữ liệu
			if err != nil {
				fmt.Println("ngày mượn sai:", err)
				fmt.Println("> ")
				break
			}
			bi := findBook(id)
			if bi < 0 {
				fmt.Printf("không tìm thấy sách id %d\n", id)
				fmt.Println("> ")
				break
			}
			if books[bi].Available == 0 {
				fmt.Printf("hết sách: %s\n", books[bi].Title)
				fmt.Println("> ")
				break
			}
			books[bi].Available--
			due := catalog.DueDate(when)
			loans = append(loans, catalog.Loan{BookID: id, BorrowedAt: when, DueAt: due})
			fmt.Printf("mượn #%d %s | lúc %s | hạn trả %s\n",
				id, books[bi].Title, when.Format(dateTimeFmt), due.Format(dayFmt))
			fmt.Println("> ")
		case "return":
			// return <id> [--date YYYY-MM-DD]
			if len(fields) < 2 {
				fmt.Println("dùng: return <id> [--date YYYY-MM-DD]")
				fmt.Println("> ")
				break
			}
			id, err := strconv.Atoi(fields[1])
			if err != nil {
				fmt.Println("id phải là số:", fields[1])
				fmt.Println("> ")
				break
			}
			when, err := parseWhen(fields[2:]) // parse trước; lỗi -> KHÔNG đổi dữ liệu
			if err != nil {
				fmt.Println("ngày trả sai:", err)
				fmt.Println("> ")
				break
			}
			li := -1
			for i := range loans {
				if loans[i].BookID == id && !loans[i].IsReturned() {
					li = i
					break
				}
			}
			if li < 0 {
				fmt.Printf("không có phiếu đang mượn cho sách id %d\n", id)
				fmt.Println("> ")
				break
			}
			loans[li].MarkReturned(when)
			if bi := findBook(id); bi >= 0 && books[bi].Available < books[bi].Copies {
				books[bi].Available++
			}
			if days := catalog.LateDays(loans[li].DueAt, when); days > 0 {
				fmt.Printf("trả #%d lúc %s | trễ %d ngày, phí %d đồng\n",
					id, when.Format(dateTimeFmt), days, catalog.LateFeeFor(loans[li].DueAt, when))
			} else {
				fmt.Printf("trả #%d lúc %s | đúng hạn, không phí\n", id, when.Format(dateTimeFmt))
			}
			fmt.Println("> ")
		case "fees":
			// fees                        -> bảng tra phí theo số ngày trễ
			// fees <ngày mượn> <ngày trả> -> phí 1 phiếu theo ngày lịch VN (yyyy-mm-dd)
			if len(fields) >= 3 {
				borrowed, err1 := time.ParseInLocation(time.DateOnly, fields[1], catalog.VN)
				returned, err2 := time.ParseInLocation(time.DateOnly, fields[2], catalog.VN)
				if err1 != nil || err2 != nil {
					fmt.Println("ngày sai định dạng, dùng: fees <mượn> <trả> (vd: fees 2026-10-08 2026-10-25)")
					fmt.Println("> ")
					break
				}
				due := catalog.DueDate(borrowed)
				fmt.Printf("mượn %s -> hạn %s -> trả %s: trễ %d ngày, phí %d đồng\n",
					fields[1], due.Format(time.DateOnly), fields[2],
					catalog.LateDays(due, returned), catalog.LateFeeFor(due, returned))
				fmt.Println("> ")
				break
			}
			fmt.Println("Ngày trễ | Phí (đồng)")
			for d := range 26 { // 0..25
				if d%5 != 0 {
					continue
				}
				fmt.Printf("%8d | %d\n", d, catalog.LateFee(d))
			}
			fmt.Println("dùng: fees <mượn> <trả> để tính 1 phiếu (vd: fees 2026-10-08 2026-10-25)")
			fmt.Println("> ")
		case "overdue":
			// liệt kê phiếu chưa trả đã quá hạn tính đến hôm nay, kèm số ngày trễ
			now := time.Now()
			found := false
			for _, l := range loans {
				if l.IsReturned() {
					continue
				}
				if days := catalog.LateDays(l.DueAt, now); days > 0 {
					found = true
					title := "?"
					if bi := findBook(l.BookID); bi >= 0 {
						title = books[bi].Title
					}
					fmt.Printf("QUÁ HẠN #%d %s | hạn %s | trễ %d ngày\n",
						l.BookID, title, l.DueAt.Format(dayFmt), days)
				}
			}
			if !found {
				fmt.Println("không có phiếu quá hạn")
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
			// ghi báo cáo tồn kho ra file
			if err := store.WriteReport("data/report.txt", books); err != nil {
				fmt.Println("ghi report lỗi:", err)
			} else {
				fmt.Println("đã ghi data/report.txt")
			}
			fmt.Println("> ")
		case "group":
			g := c.GroupByGenre()
			fmt.Printf("%v có %d cuốn\n", catalog.GenreName(catalog.Fiction), len(g[catalog.Fiction]))
			fmt.Println("> ")
		case "import":
			// import <thư-mục>: nhập mọi .csv trong cây, gộp catalog, sao lưu
			if len(fields) < 2 {
				fmt.Println("dùng: import <thư-mục>, vd: import data/import")
				fmt.Println("> ")
				break
			}
			updated, nBooks, nFiles, err := store.ImportDir(fields[1], "data/backup", books)
			if err != nil {
				fmt.Println("import lỗi:", err)
			} else {
				books = updated
				fmt.Printf("đã nhập %d sách từ %d file\n", nBooks, nFiles)
			}
			fmt.Println("> ")
		case "remote-list":
			// check len + domain
			api := "http://localhost:8080" // mặc định
			if len(fields) >= 3 && fields[1] == "--api" {
				api = fields[2] // remote-list --api http://...
			}
			remote, err := apiclient.ListBooks(api)
			if err != nil {
				fmt.Println("remote-list lỗi:", err) // vd: connection refused khi server tắt
				fmt.Println("> ")
				break
			}

			PrintList(remote)
			fmt.Println("> ")

		case "quit":
			// lưu catalog ra file trước khi thoát
			if err := store.SaveFile(booksPath, books); err != nil {
				fmt.Println("lưu lỗi:", err)
			} else {
				fmt.Println("đã lưu", booksPath)
			}
			break loop
		default:
			fmt.Printf("lệnh không hợp lệ: %q\n", cmd)
			fmt.Println("> ")
		}

	}

}
