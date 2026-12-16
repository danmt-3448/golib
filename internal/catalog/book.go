package catalog

import "fmt"

type Book struct {
	ID        int
	ISBN      string // 13 chữ số, duy nhất
	Title     string
	Author    string
	Year      int
	Genre     Genre
	Copies    int // tổng số bản
	Available int // số bản còn trên kệ
}

type EBook struct {
	Book       // nhúng: trường và method của Book được đẩy lên
	FileSizeMB int
}

func (b Book) IsAvailable() bool { return b.Available > 0 }

func (b Book) Label() string {
	return fmt.Sprintf("%s (%d)", b.Title, b.Year)
}

// Borrow giảm số bản còn trên kệ; trả false nếu đã hết.
func (b *Book) Borrow() bool {
	if b.Available == 0 {
		return false
	}
	b.Available--
	return true
}

// Return tăng số bản còn trên kệ, không vượt quá tổng số bản.
func (b *Book) Return() {
	if b.Available < b.Copies {
		b.Available++
	}
}

func (b Book) BorrowWrong() { b.Available-- } // SAI: sửa bản sao!

func (b Book) String() string {
	return fmt.Sprintf("#%d %s [%v] %d/%d",
		b.ID, b.Label(), b.Genre, b.Available, b.Copies)
}

func (e EBook) String() string {
	return fmt.Sprintf("%s | %dMB", e.Book.String(), e.FileSizeMB)
}
