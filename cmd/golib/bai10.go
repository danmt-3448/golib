package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// Cách 1
func openCatalog(path string) {
	f, err := os.Open(path) // = OpenFile(path, O_RDONLY, 0)
	if err != nil {
		switch {
		case errors.Is(err, fs.ErrNotExist):
			fmt.Println("chưa có file, dùng catalog rỗng")
		case errors.Is(err, fs.ErrPermission):
			fmt.Println("không có quyền đọc:", err)
		default:
			fmt.Println("lỗi khác:", err)
		}
		return
	}
	defer f.Close() // đặt ngay sau khi kiểm tra err
	fmt.Println("đã mở", f.Name())
}

// Cách 2a: os.ReadFile — tiện nhất, tự mở & đóng file
func readWholeFile(path string) error {
	data, err := os.ReadFile(path) // data là []byte CHỨA TOÀN BỘ file
	if err != nil {
		return err // đọc hết file KHÔNG trả io.EOF, err==nil là bình thường
	}

	fmt.Printf("đọc %d byte\n", len(data))
	fmt.Println("nội dung:")
	fmt.Println(string(data)) // []byte -> string để in ra

	return nil
}

// Cách 2b: io.ReadAll — khi bạn đã có sẵn một io.Reader (không chỉ file)
func readAllFrom(r io.Reader) ([]byte, error) {
	return io.ReadAll(r) // đọc r cho tới hết, trả toàn bộ byte
}

// Cách 3
func readChunks(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	buf := make([]byte, 16) // mỗi lần đọc tối đa 16 byte
	for {
		n, err := f.Read(buf)
		if n > 0 { // xử lý n byte TRƯỚC khi xét err
			fmt.Printf("%2d byte: %q\n", n, buf[:n])
		}
		if errors.Is(err, io.EOF) {
			return nil // hết file: không phải lỗi
		}
		if err != nil {
			return err
		}
	}
}

// file "id,title\n1,Go\n2,Clean Code\n" (27 byte) in ra:
// 16 byte: "id,title\n1,Go\n2,"
// 11 byte: "Clean Code\n"

func countLines(path string) (int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	sc := bufio.NewScanner(f) // mặc định tách theo dòng
	// sc.Buffer(make([]byte, 0, 64*1024), 1<<20) // dòng tới 1 MB
	n := 0
	for sc.Scan() {
		n++ // sc.Text() là nội dung dòng
	}
	return n, sc.Err() // nil nếu dừng do hết file
}

// So sánh nhanh để chọn
// - File nhỏ, muốn gọn → os.ReadFile (1 dòng là xong).
// - File text/log/CSV, xử lý từng dòng → bufio.Scanner (nhớ check sc.Err() + nới buffer nếu dòng dài).
// - File rất lớn (binary), cần kiểm soát RAM chặt → f.Read(buf) theo khối (nhớ xử lý n trước err).

func Bai10() {
	// ghi nối tiếp vào log, tạo mới nếu chưa có
	// logf, err := os.OpenFile("golib.log",
	// 	os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)

	// fmt.Println(logf)
	// fmt.Println(err)

	// n, _ := io.Copy(os.Stdout, strings.NewReader("GoLib v0.10\n"))
	// fmt.Println(n) // 12

	// w := io.MultiWriter(logf, os.Stdout) // logf là *os.File đã mở
	// io.WriteString(w, "đã nạp 2 sách\n") // ra cả màn hình lẫn file

	// size, _ := io.Copy(io.Discard, f) // đếm kích thước, không giữ dữ liệu
	// fmt.Println(size)

	MenuCli()

	// Cách chạy Bài 2 (tóm gọn)
	// Không cần dựng file trước — app tự nạp data/books.csv (chưa có thì dùng seed).
	//
	// Chạy app + gõ lệnh (thêm sách rồi lưu):
	// go run ./cmd/golib
	// add 9786041111111 2024 Tech 3 Lập trình Go
	// quit                      // <- lúc này GHI data/books.csv
	//
	// Chạy LẠI, sách vừa thêm vẫn còn (đã nạp từ file):
	// go run ./cmd/golib
	// list                      // thấy sách #... vừa add
	// quit
	//
	// Lệnh report ghi data/report.txt:
	// go run ./cmd/golib
	// report
	// quit
	// -> terminal: wc -l data/report.txt   (= đúng số sách)
	//               cat data/books.csv       (xem file catalog đã lưu)

	// Cách chạy Bài 3 (tóm gọn)
	// Dựng cây mẫu (1 lần):
	// mkdir -p data/import/kho data/import/.cache
	// cat > data/import/a.csv <<'EOF'
	// id,isbn,title,author,year,genre,copies,available
	// 10,9781111111111,Book A1,Author A,2020,Tech,3,3
	// 11,9782222222222,Book A2,Author B,2021,Science,2,2
	// EOF
	// cat > data/import/kho/b.csv <<'EOF'
	// id,isbn,title,author,year,genre,copies,available
	// 20,9783333333333,Book B1,Author C,2022,History,4,4
	// EOF
	// echo x > data/import/note.txt

	// Chạy app + gõ lệnh:
	// go run ./cmd/golib
	// import data/import
	// list
}
