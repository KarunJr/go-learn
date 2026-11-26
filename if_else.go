package main

import (
	"fmt"
)

func main() {
	num := 20
	if(num == 20) {
		fmt.Println(num % 10)
		fmt.Printf("%t\n", true);
		// return "Hello"
	}

	if num == 24 || 10 % num > 5 {
		fmt.Printf("Omg you are right\n")
	}
	if num == 20 && 10 % num > 5 {
		fmt.Printf("Omg you are right\n")
	}
}