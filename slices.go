package main 

import (
	"fmt"
	"slices"
)

func main() {
	var s []int
	fmt.Println("Emp:", s, s == nil, len(s) == 0)
	s = make([]int, 3)
	s1 := []int{15, 12, 33}
	slices.Sort(s1)
	s[0] = 1
	s[1] = 34
	s[2] = 49
	s = append(s, 1,2,3)
	s = append(s, s1...)
	slices.Sort(s)
	fmt.Println(s)
	fmt.Println(s1)
	fmt.Println(s1[0])
	for i := range len(s1) {
		fmt.Println(s[i]);
		s1[i] = s1[i] + 1
	}
	fmt.Println("After ",s1)
}