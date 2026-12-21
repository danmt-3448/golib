package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/danmt-3448/golib/internal/catalog"
)

// FindCSV tìm mọi file .csv trong cây thư mục, bỏ qua thư mục ẩn.
func FindCSV(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root,
		func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err // không đọc được một mục: dừng duyệt
			}
			if d.IsDir() && path != root && d.Name()[0] == '.' {
				return filepath.SkipDir // bỏ cả nhánh ẩn (.git, ...)
			}
			if !d.IsDir() && filepath.Ext(path) == ".csv" {
				files = append(files, path) // góp file .csv
			}
			return nil
		})
	return files, err
}

// CopyFile sao lưu src sang dst mà không nạp cả file vào RAM.
func CopyFile(dst, src string) (n int64, err error) {
	in, err := os.Open(src) // mở nguồn (đọc)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	out, err := os.Create(dst) // tạo đích (ghi)
	if err != nil {
		return 0, err
	}
	defer func() { // file GHI → bắt lỗi Close
		if cerr := out.Close(); cerr != nil && err == nil {
			err = cerr
		}
	}()

	return io.Copy(out, in) // chép thẳng src -> dst qua buffer 32KB
}

// LoadFile đọc catalog từ file CSV.
// File chưa tồn tại → trả catalog rỗng (không coi là lỗi); lỗi khác thì trả.
func LoadFile(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil // chưa có file: catalog rỗng
		}
		return nil, err // lỗi khác (quyền...): trả lên
	}
	defer f.Close()
	return ReadBooks(f)
}

// SaveFile ghi catalog ra file CSV; trả cả lỗi Close theo mẫu named result.
func SaveFile(path string, books []catalog.Book) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr // Close lỗi = dữ liệu có thể chưa ghi xong
		}
	}()
	return WriteBooks(f, books)
}

// WriteReport ghi báo cáo tồn kho ra file text qua bufio.Writer + fmt.Fprintf;
// trả cả lỗi Flush lẫn Close theo mẫu named result.
func WriteReport(path string, books []catalog.Book) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = cerr // Close lỗi = dữ liệu có thể chưa ghi xong
		}
	}()
	w := bufio.NewWriter(f) // gom nhiều lần ghi nhỏ
	for _, b := range books {
		fmt.Fprintf(w, "%-28s %d/%d\n", b.Title, b.Available, b.Copies)
	}
	return w.Flush() // quên Flush = file thiếu phần cuối hoặc rỗng
}
