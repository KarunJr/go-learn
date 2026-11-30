package main

import "fmt"

func SliceIndex[S ~[]E, E comparable](s S, v E) int {
	for i := range s {
		if s[i] == v {
			return i;
		}
	}
	return -1;
}

func GenFuc[valA any, valB any, rt any](a valA, b valB) rt {

	var result rt = a + b
	return result
}

func main () {
	s := []string{"Kamala", "Gokarna"}
	idx := SliceIndex(s, "Gokarna")
	fmt.Println(idx);
	
	test := GenFuc[string, string, string]("Karun", "Ghimire")
	fmt.Println(test);
}