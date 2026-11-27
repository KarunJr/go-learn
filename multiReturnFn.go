package main

import (
	"fmt"
)

func add (a, b int) (string, int){
	return "The sume of two number is: ", a+b
}

func main() {
	msg, val := add(24, 6)
	fmt.Println(msg);
	fmt.Println(val);
}