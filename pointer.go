package main

import (
	"fmt"
)

/*
 *: it points the memory address of the variable
 &: it gives the memory address of the variable
*/

func callByValue(value int){
	value = 10
}

func pointingAddress(address *int){
	*address = 10;
}

func main(){
	i := 0
	fmt.Println("initial:", i)
	// fmt.Println("Address of i:", *i)

	callByValue(i)
	fmt.Println("CallByValue:", i)

	pointingAddress(&i)
	fmt.Println("PassByReference:", i)


	p := new(42)
	fmt.Println("Value at *p:", *p)
	pointingAddress(p)
	fmt.Println("Value at *p:", &p)
}