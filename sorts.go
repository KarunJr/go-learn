package main

import (
	"fmt"
	"slices"
)

func main() {
	words := []string {"z", "w", "y"}

	slices.Sort(words)
	fmt.Println(words)

	numbers := []int {544, 12, 567, 12}
	slices.Sort(numbers)
	fmt.Println(numbers)

	s := slices.IsSorted(words)
	fmt.Println(s)
}