package main

import (
	"fmt"
	"time"

	"golib/internal/catalog"
)

func main() {
	vn, _ := time.LoadLocation("Asia/Ho_Chi_Minh")
	due := time.Date(2026, 12, 01, 0, 0, 0, 0, vn)
	returned := time.Date(2026, 12, 10, 0, 0, 0, 0, vn)
	fmt.Println("LateDays      =", catalog.LateDays(due, returned))
	fmt.Println("DueDate(due)  =", catalog.DueDate(due))
}
