package main

import (
	"fmt"

	"github.com/danmt-3448/golib/internal/catalog"

	crand "crypto/rand"
	"math/rand/v2"
)

var version = initVersion()

func initVersion() string {
	fmt.Println("main: khởi tạo biến version")
	return "0.2"
}

func init() {
	fmt.Println("main: init")
}

func main() {
	fmt.Println("main: GoLib v" + version)
	n := catalog.Add(" Lão Hạc ")
	fmt.Println("Số đầu sách:", n, "- tối đa mượn:", catalog.MaxLoads)
	fmt.Println("Count:", catalog.Count(1))

	fmt.Println("rand.IntN(100)", rand.IntN(100))
	fmt.Println("crand.Text()", crand.Text())
}
