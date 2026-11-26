package main
 import (
	"fmt"
	"time"
 )

 func main () {
	t := time.Now()
	switch {
	case t.Hour() < 12:
			fmt.Println("Good Morning")
	default:
		fmt.Println("Good Afternoon")
	}

	i := 1
	fmt.Print("Write ", i, " as ")
	switch {
	case i == 1:
		fmt.Println("one")
	case i == 2:
		fmt.Println("two")
	default:
		fmt.Print("Sorry, what do you mean")
	}

	var run_time int
	var num1, num2 int
	var operator string
	fmt.Print("Enter how many should i ask: ")
	fmt.Scan(&run_time)
	
	for range run_time {
		fmt.Print("Enter two number: ")
		fmt.Scan(&num1, &num2)
		fmt.Print("Enter operator (+,-,*,/): ")
		fmt.Scan(&operator)
		switch operator {
		case "+":
			fmt.Println(num1 + num2)
		case "-":
			fmt.Println(num1 - num2)
		case "*":
			fmt.Println(num1 * num2)
		case "/":
			fmt.Println(num1 / num2)
		default:
			return
		}
	}
 }