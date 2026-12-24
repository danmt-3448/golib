package catalog

import (
	"fmt"
	"slices"
)

// genreNames: tên thể loại dạng chữ thường cho JSON.
// Khác String() (viết hoa, dùng để hiển thị) — đây là hợp đồng dữ liệu API.
var genreNames = []string{"fiction", "science", "history", "tech"}

// MarshalText: Genre -> chuỗi thường. encoding/json tự bọc dấu nháy;
// kiểu có MarshalText còn dùng được làm khoá của map.
func (g Genre) MarshalText() ([]byte, error) {
	if g < 0 || int(g) >= len(genreNames) {
		return nil, fmt.Errorf("genre không hợp lệ: %d", int(g))
	}
	return []byte(genreNames[g]), nil
}

// UnmarshalText: chuỗi thường -> Genre. Receiver con trỏ vì phải sửa giá trị gốc.
func (g *Genre) UnmarshalText(b []byte) error {
	i := slices.Index(genreNames, string(b))
	if i < 0 {
		return fmt.Errorf("genre %q không hợp lệ", b)
	}
	*g = Genre(i)
	return nil
}
