package main 

import (
	"fmt"
	// "maps"
)

func main() {
	// Initializing empty map
	var empMap = make(map[string]int)

	empMap["Karun"] = 9840418283
	// empMap["Karun"] = 9767249822
	empMap["Kamala"] = 9841389538

	emp := []int{9,7,11}

	fmt.Println(empMap)
	
	emp = append(emp, 45,12)
	fmt.Println(emp)
	fmt.Println(len(emp))


	valueMap := map[int]string {1: "Apple", 2: "Ball"}
	// fmt.Printf("[%d]: [%s]", 1, valueMap[1])

	for i := range len(valueMap){
		fmt.Printf("[%d]: %s\n", i + 1, valueMap[i + 1])
	}
}