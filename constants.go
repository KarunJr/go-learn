package main

import (
	"fmt"
	// "math"
)

/*
Constant declares a constant value, which cant be change in run time neither in compile time.
How to define it:
const var_name = value

const value cant be untype which can be check later.
We may or may not define the type, we can put the type inside function
*/

const PI float64 = 3.14
var PIE = 12.54
func main() {
	fmt.Printf("Type of PI is: %T\nConstant value of PI is: %.2f\n\n", PI, PI)
	num := int64(PIE)
	var num2 int = int(PIE)
	fmt.Printf("Type of num is: %T\nInteger value of num is: %d\n\n", num, num)
	fmt.Printf("Type of num is: %T\nInteger value of num is: %d\n", num2, num2)
}