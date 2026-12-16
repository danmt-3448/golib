package catalog

// 3.2 — Cấp phát trước và đo bằng benchmark.

// TitlesGrow gom tiêu đề nhưng để append tự mở rộng cap (cấp phát lại nhiều lần).
func TitlesGrow(books []Book) []string {
	var out []string // cap 0 → append cấp phát lại nhiều lần
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// TitlesPrealloc cấp phát một lần vì đã biết trước số phần tử.
func TitlesPrealloc(books []Book) []string {
	out := make([]string, 0, len(books)) // cap = len(books), len 0 để dùng với append
	for _, b := range books {
		out = append(out, b.Title)
	}
	return out
}

// IndexByISBN dựng map tra sách theo ISBN, gợi ý dung lượng để map khỏi mở rộng nhiều lần.
// Lưu cả Book by value → mỗi entry nặng (~80 byte/cuốn).
func IndexByISBN(books []Book) map[string]Book {
	m := make(map[string]Book, len(books))
	for _, b := range books {
		m[b.ISBN] = b
	}
	return m
}

// IndexByISBNPos lưu VỊ TRÍ trong slice thay vì cả Book → mỗi entry chỉ 8 byte.
// Tra ra index rồi dùng books[i] để lấy sách thật.
func IndexByISBNPos(books []Book) map[string]int {
	m := make(map[string]int, len(books))
	for i, b := range books {
		m[b.ISBN] = i
	}
	return m
}
