package main

import (
	"fmt"

	"rsc.io/quote"
)

var version = "0.1"

func main() {
	fmt.Println(banner(version))
	fmt.Println(quote.Go())
}
