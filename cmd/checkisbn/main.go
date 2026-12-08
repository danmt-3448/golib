package main

import (
	"fmt"

	"github.com/danmt-3448/isbn"
)

func main() {
	fmt.Println(`isbn.Valid("9786041234567"): `, isbn.Valid("9786041234567"))
	fmt.Println(`isbn.Valid("123"): `, isbn.Valid("123"))
}
