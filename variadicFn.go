package main

import (
	"fmt"
)

func sum (num ...int) int{
	total := 0
	for i := range num {
		total += num[i]
	}

	return total
}

func concatString(sentence ...string) string {
	var completeSen string;

	for i := range sentence {
		completeSen = completeSen + " " + sentence[i]
	}
	return completeSen
}

func main(){
	val := sum(10, 20, 30)
	fmt.Println(val)
	para := concatString("My", "name", "is", "Karun Ghimire")
	fmt.Println(para)
}