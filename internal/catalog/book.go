package catalog

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Book struct {
	ID        int    `json:"id"`
	ISBN      string `json:"isbn"` // 13 chữ số, duy nhất
	Title     string `json:"title"`
	Author    string `json:"author,omitempty"`
	Year      int    `json:"year,omitzero"`
	Genre     Genre  `json:"genre"`
	Copies    int    `json:"copies"`    // tổng số bản
	Available int    `json:"available"` // số bản còn trên kệ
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

func (b Book) Validate() error {
	var errs []error
	if len(b.ISBN) != 13 {
		errs = append(errs,
			&ValidationError{"ISBN", "must have 13 digits"})
	}
	if strings.TrimSpace(b.Title) == "" {
		errs = append(errs, &ValidationError{"Title", "is empty"})
	}
	if b.Copies < 1 {
		errs = append(errs, &ValidationError{"Copies", "must be >= 1"})
	}
	if b.Available < 0 || b.Available > b.Copies {
		errs = append(errs,
			&ValidationError{"Available", "must be in [0, Copies]"})
	}
	return errors.Join(errs...) // nil nếu errs rỗng
}

func ParseLine(line string) Book {
	f := strings.Split(line, ";")
	year, err := strconv.Atoi(f[2]) // panic nếu year rác → SafeParse bắt thành error
	if err != nil {
		panic(fmt.Sprintf("year không hợp lệ: %q", f[2]))
	}
	return Book{ISBN: f[0], Title: f[1], Year: year}
}

// SafeParse: ranh giới biến panic thành error
func SafeParse(line string) (b Book, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf(
				"parse %q: panic: %v", line, r,
			)
		}
	}()
	return ParseLine(line), nil
}

func ParseGenre(s string) (Genre, error) {
	switch s {
	case "Fiction":
		return Fiction, nil
	case "Science":
		return Science, nil
	case "History":
		return History, nil
	case "Tech":
		return Tech, nil
	default:
		return Genre(-1), fmt.Errorf("thể loại không hợp lệ: %q", s)
	}
}

// ---- parseBook: []string (8 cột) -> Book ----
func ParseBook(rec []string) (Book, error) {
	// phòng thủ: đủ 8 cột mới parse (thường FieldsPerRecord đã lo, nhưng check cho chắc nếu gọi parseBook từ chỗ khác)
	if len(rec) != 8 {
		return Book{}, fmt.Errorf("cần 8 cột, có %d", len(rec))
	}

	// cột 0: id (int)
	id, err := strconv.Atoi(rec[0])
	if err != nil {
		return Book{}, fmt.Errorf("cột id: %w", err)
	}

	// cột 4: year (int)
	year, err := strconv.Atoi(rec[4])
	if err != nil {
		return Book{}, fmt.Errorf("cột year: %w", err)
	}

	// cột 5: genre (enum) — dùng ParseGenre tự viết
	genre, err := ParseGenre(rec[5])
	if err != nil {
		return Book{}, fmt.Errorf("cột genre: %w", err)
	}

	// cột 6: copies (int)
	copies, err := strconv.Atoi(rec[6])
	if err != nil {
		return Book{}, fmt.Errorf("cột copies: %w", err)
	}

	// cột 7: available (int)
	available, err := strconv.Atoi(rec[7])
	if err != nil {
		return Book{}, fmt.Errorf("cột available: %w", err)
	}

	// cột 1,2,3 là string — gán thẳng, không cần parse
	return Book{
		ID:        id,
		ISBN:      rec[1],
		Title:     rec[2],
		Author:    rec[3],
		Year:      year,
		Genre:     genre,
		Copies:    copies,
		Available: available,
	}, nil
}
