package store

import (
	"os"
	"path/filepath"

	"github.com/danmt-3448/golib/internal/catalog"
)

// readBooksFromFile mở MỘT file trong hàm riêng để defer Close chạy sau từng file
// (tránh "too many open files" khi duyệt nhiều file).
func readBooksFromFile(path string) ([]catalog.Book, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadBooks(f)
}

// mergeBook gộp một sách vào danh sách: trùng ISBN thì cộng Copies/Available,
// chưa có thì thêm mới.
func mergeBook(books []catalog.Book, nb catalog.Book) []catalog.Book {
	for i := range books {
		if books[i].ISBN == nb.ISBN {
			books[i].Copies += nb.Copies
			books[i].Available += nb.Available
			return books
		}
	}
	return append(books, nb)
}

// ImportDir đọc mọi file .csv trong root (bỏ thư mục ẩn), gộp vào books, và sao
// lưu mỗi file đã nhập sang backupDir. Trả catalog mới, số sách nhập, số file.
func ImportDir(root, backupDir string, books []catalog.Book) (updated []catalog.Book, nBooks, nFiles int, err error) {
	files, err := FindCSV(root)
	if err != nil {
		return books, 0, 0, err
	}
	if err := os.MkdirAll(backupDir, 0o755); err != nil {
		return books, 0, 0, err
	}

	for _, path := range files {
		recs, err := readBooksFromFile(path)
		if err != nil {
			return books, nBooks, nFiles, err
		}
		for _, b := range recs {
			books = mergeBook(books, b)
			nBooks++
		}
		// sao lưu file vừa nhập sang backupDir (tên file giữ nguyên)
		dst := filepath.Join(backupDir, filepath.Base(path))
		if _, err := CopyFile(dst, path); err != nil {
			return books, nBooks, nFiles, err
		}
		nFiles++
	}
	return books, nBooks, nFiles, nil
}
