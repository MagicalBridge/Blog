package main

import "fmt"

func main() {
	var a []int   // nil 切片
	b := []int{}  // 空切片

	fmt.Printf("a: %v, len: %d, cap: %d, nil: %t\n", a, len(a), cap(a), a == nil)
	fmt.Printf("b: %v, len: %d, cap: %d, nil: %t\n", b, len(b), cap(b), b == nil)
}
