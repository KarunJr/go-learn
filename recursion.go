package main

import (
	"fmt"
)

func fact(num int) int {
	if (num == 0){
		return 1
	}

	return num * fact(num -1)
}

func fib(n int) int {
	if n < 2 {
		return n
	}
	return fib(n - 1) + fib(n - 2)
}

func main() {
	total := fib(7)
	fmt.Println(total)

	fmt.Println(fact(5))
}