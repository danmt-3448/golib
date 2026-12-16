package catalog

type Genre int

// Các thể loại; iota bắt đầu từ 0 trong mỗi khối const.
const (
	Fiction Genre = iota // 0
	Science              // 1
	History              // 2
	Tech                 // 3
)

// GenreName đổi Genre sang tên bằng switch.
func GenreName(g Genre) string {
	switch g {
	case Fiction:
		return "Fiction"
	case Science:
		return "Science"
	case History:
		return "History"
	case Tech:
		return "Tech"
	default:
		return "Unknown"
	}
}

// String cho Genre in ra tên thay vì số (fmt tự gọi khi dùng %s/%v).
func (g Genre) String() string { return GenreName(g) }

// Quy tắc nghiệp vụ (hằng không kiểu).
const (
	MaxLoans   = 3       // số sách mượn tối đa cùng lúc
	LoanDays   = 14      // hạn trả (ngày)
	FinePerDay = 5_000   // phí trễ hạn mỗi ngày (đồng)
	MaxFine    = 100_000 // phí tối đa mỗi phiếu mượn
)

type Weekday int

const (
	_       Weekday = iota // bỏ qua 0
	Monday                 // 1
	Tuesday                // 2
)

const (
	A, B = iota, iota * 10 // 0 0  (cùng một dòng: cùng giá trị iota)
	C, D                   // 1 10
)

// 3A4
// TotalFine cộng phí của nhiều phiếu mượn (hàm variadic).
func TotalFine(fees ...int) int {
	total := 0
	for _, f := range fees {
		total += f
	}
	return total
}

// FeeInfo trả về phí và cho biết phí đã chạm trần chưa.
func FeeInfo(daysLate int) (fee int, capped bool) {
	fee = LateFee(daysLate)
	capped = fee == MaxFine
	return fee, capped
}

// 3A5
// NewIDGen trả về closure sinh ID tăng dần bắt đầu từ start.
func NewIDGen(start int) func() int {
	next := start
	return func() int {
		id := next
		next++ // sửa biến của hàm bao ngoài
		return id
	}
}

// 3B2
// FeeRule là kiểu hàm tính phí theo số ngày trễ.
type FeeRule func(daysLate int) int

// PerDay tạo quy tắc phí theo ngày có trần.
func PerDay(rate, limit int) FeeRule {
	return func(d int) int {
		if d <= 0 {
			return 0
		}
		return min(d*rate, limit)
	}
}

// apply áp quy tắc cho nhiều phiếu (nhận hàm làm tham số).
func Apply(rule FeeRule, days ...int) int {
	total := 0
	for _, d := range days {
		total += rule(d)
	}
	return total
}
