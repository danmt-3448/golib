package main

import (
	"fmt"
	"unicode/utf8"
)

func TypesDemo() {
	var small int8 = 127
	small++
	fmt.Println(small)
	fmt.Println(7/2, 7%2, 7.0/2)

	title := "Dế Mèn"
	fmt.Println(len(title), utf8.RuneCountInString(title))

	days, perDay := 3, 5_000 // phan tach chu so cho de doc
	rate := 1.5
	fee := float64(days*perDay) * rate //chuyen kieu tuong minh
	fmt.Println(fee)
}
