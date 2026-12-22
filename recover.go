package main

import "fmt"

func main() {
	var num1, num2 int
	var operator string

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recovered. \n Error: ", r)
		}
	}()
	for {
		fmt.Println("Enter number: ")
		fmt.Scan(&num1, &num2)
		fmt.Println("Enter operator(+, -, *, /): ")
		fmt.Scan(&operator)
		switch operator{
		case "+":
			fmt.Println(num1 + num2)
	
		case "/":
			if num2 == 0 {
				panic("Can't divide by zero")
			}
			fmt.Println(num1 / num2)
		default:
			fmt.Println("Sorry wrong input")
		}
	}
}