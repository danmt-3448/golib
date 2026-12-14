package main

import (
	"fmt"

	"github.com/danmt-3448/golib/internal/store"
)

// crand "crypto/rand"

// var version = initVersion()

// func initVersion() string {
// 	fmt.Println("main: khởi tạo biến version")
// 	return "0.2"
// }

// func init() {
// 	fmt.Println("main: init")
// }

func main() {
	// fmt.Println("main: GoLib v" + version)
	// n := catalog.Add(" Lão Hạc ")
	// fmt.Println("Số đầu sách:", n, "- tối đa mượn:", catalog.MaxLoans)
	// fmt.Println("Count:", catalog.Count(1))

	// fmt.Println("rand.IntN(100)", rand.IntN(100))
	// fmt.Println("crand.Text()", crand.Text())

	// fmt.Println(catalog.Fiction, catalog.Tech, catalog.MaxLoans, catalog.LoanDays)
	// fmt.Println("\n==============TypesDemo=================")
	// TypesDemo()

	// fmt.Println("\n==============Call3A4=================")
	// fmt.Println(catalog.TotalFine())
	// fmt.Println(catalog.TotalFine(5_000, 10_000))
	// fee, _ := catalog.FeeInfo(25)
	// fmt.Println(fee)

	// fmt.Println("\n==============Call3A5=================")
	// nextID := catalog.NewIDGen(1)
	// fmt.Println(nextID(), nextID(), nextID())
	// other := catalog.NewIDGen(100)
	// fmt.Println(other(), nextID())

	// fmt.Println("\n==============Call3A6=================")
	// avail1 := 1
	// avail2 := 100
	// fmt.Println(catalog.Borrow(&avail1), avail1)
	// fmt.Println(catalog.Borrow(&avail2), avail2)
	// fmt.Println(avail1, avail2)

	// fmt.Println("\n==============Call3B2=================")
	// standard := catalog.PerDay(5.000, 100.000)
	// vip := catalog.PerDay(2.000, 40.000)
	// fmt.Printf("standard = %d, vip= %d\n", standard(5), vip(5))
	// fmt.Println(catalog.Apply(standard, 1, 3, 30))
	// fmt.Println(catalog.Apply(vip, 1, 3, 30))

	// var printers []func()
	// for i := range 3 {
	// 	printers = append(printers, func() { fmt.Print(i, " ") })
	// }
	// for _, p := range printers {
	// 	p()
	// }

	// fmt.Println("\n==============Call4A4=================")
	// DemoBreakContinue()

	fmt.Println("\n==============Call5=================")
	books := store.NewRepo[string, store.Book]()
	members := store.NewRepo[int, store.Member]()
	members.Put(1, store.Member{Id: 1, Name: "An"})
	members.Put(1, store.Member{Id: 2, Name: "Binh"})
	books.Put("9786041000001", store.Book{ISBN: "9786041000001", Title: "Dế Mèn", Year: 1941})
	books.Put("9786041000002", store.Book{ISBN: "9786041000002", Title: "Tắt Đèn", Year: 1950})
	fmt.Println(books, members)

	DemoBreakContinue()

}
