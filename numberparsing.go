package main

import (
	"fmt"
	"strconv"
)

func add(a int, b int) int {
	return a + b
}

func main() {
	var a, b  string
	fmt.Print("Enter number A and B: ")
	fmt.Scan(&a, &b)

	// num1, _ := strconv.ParseInt(a, 0, 64)
	// num2, _ := strconv.ParseInt(b, 0, 64)
	num1, _ := strconv.Atoi(a)
	num2, _ := strconv.Atoi(b)
	res := add(num1, num2)
	fmt.Println(res)

}