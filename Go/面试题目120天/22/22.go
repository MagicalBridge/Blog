package main

import "fmt"

func main() {
	var x string // 零值为空字符串 ""
	if x == "" {
		x = "default"
	}
	fmt.Println(x)
}
