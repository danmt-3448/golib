package main

import (
	"fmt"

	"github.com/danmt-3448/golib/internal/catalog"
	"github.com/danmt-3448/golib/internal/store"
)

func Describe(v any) string {
	switch x := v.(type) {
	case nil:
		return "nil"
	case int:
		return fmt.Sprintf("int %d", x)
	case string:
		return fmt.Sprintf("string %q", x)
	case fmt.Stringer: // mọi kiểu có String() string
		return "Stringer " + x.String()
	default:
		return fmt.Sprintf("kiểu khác %T", x)
	}
}

func Bai7() {
	// b := catalog.Book{Title: "Dế Mèn phiêu lưu ký", Year: 1941}
	// f := b.Label            // method value: đã gắn với b
	// g := catalog.Book.Label // method expression: func(Book) string
	// fmt.Println(f())        // Dế Mèn phiêu lưu ký (1941) tuong tự b.Label()
	// fmt.Println(g(b))       // Dế Mèn phiêu lưu ký (1941) b.Label()
	// fmt.Println(catalog.Tech.Valid(), catalog.Genre(9).Valid())
	// true false

	// b := catalog.Book{Title: "Go", Copies: 2, Available: 2}
	// b.BorrowWrong()
	// fmt.Println(b.Available) // 2: chỉ bản sao bị giảm
	// b.Borrow()               // Go tự viết thành (&b).Borrow()
	// fmt.Println(b.Available) // 1
	// p := &b
	// fmt.Println(p.IsAvailable()) // true: Go tự viết (*p).IsAvailable()

	// var s store.Store = store.NewMemoryStore() // *MemoryStore thoả Store
	// s.Add(catalog.Book{Title: "Clean Code", Copies: 3, Available: 3})
	// s.Add(catalog.Book{Title: "Go in Action", Copies: 2, Available: 1})
	// fmt.Println(store.CountAvailable(s)) // 4

	// b := catalog.Book{ID: 1, Title: "Sapiens", Year: 2011,
	// 	Genre: catalog.History, Copies: 3, Available: 2}
	// fmt.Println(catalog.Tech) // Tech
	// fmt.Println(b)            // #1 Sapiens (2011) [History] 2/3
	// // in: Science | 1
	// fmt.Printf("%v | %d\n", catalog.Science, catalog.Science)

	// var ms *store.MemberStore        // con trỏ nil
	// var s store.Store = ms           // interface = (*MemoryStore, nil)
	// fmt.Println(ms == nil, s == nil) // true false
	// fmt.Println("*MemberStore", ms)
	// fmt.Println("store interface", s)

	// var v any = "hello"
	// s := v.(string)
	// n, ok := v.(int)
	// fmt.Println(s, n, ok) // hello 0 false
	// // f := v.(float64)   // panic: interface conversion:
	// //                    // interface {} is string, not float64

	// var st store.Store = store.NewMemoryStore()
	// if ms, ok := st.(*store.MemberStore); ok { // lấy lại kiểu cụ thể
	// 	fmt.Println(ms.List()) // []
	// }

	// b := catalog.Book{ID: 1, Genre: catalog.Tech, Copies: 2, Available: 2}
	// b.Borrow()
	// b.Borrow()
	// b.Borrow()
	// fmt.Println(b)

	// fmt.Println(catalog.Genre(9))

	// fmt.Println("\nSample Loan: nil = chưa trả")
	// l := catalog.Loan{BookID: 1, MemberID: 7}
	// fmt.Println(l.IsReturned()) // false
	// l.MarkReturned(time.Now())  // đánh dấu đã trả
	// fmt.Println(l.IsReturned()) // true
	// fmt.Printf("loan %+v", l)

	// var _ Store = MemoryStore{}
	//	# github.com/danmt-3448/golib/cmd/golib
	//
	// cmd/golib/bai7.go:100:8: undefined: Store
	// cmd/golib/bai7.go:100:16: undefined: MemoryStore

	// fmt.Println(Describe(42))
	// fmt.Println(Describe("Go"))
	// fmt.Println(Describe(catalog.Tech))
	// fmt.Println(Describe(3.14))
	// fmt.Println(Describe(nil))

	// fmt.Println("\nSample EBook")
	// eb := catalog.EBook{
	// 	Book: catalog.Book{Title: "Learning Go", Year: 2024,
	// 		Copies: 1, Available: 1},
	// 	FileSizeMB: 12,
	// }
	// eb.Borrow()
	// fmt.Println("eb.Available", eb.Available)
	// fmt.Println("EBook in thêm size: ", eb)

	b := catalog.Book{ID: 1, Genre: catalog.Tech, Copies: 2, Available: 2}
	b2 := catalog.Book{ID: 1, Genre: catalog.Tech, Copies: 5, Available: 0}
	var s store.Store = store.NewMemoryStore()
	fmt.Println(b)
	s.Add(b)
	s.Add(b2)
	fmt.Printf("%+v \n", s.List())
	fmt.Println(store.Report(s))

}
