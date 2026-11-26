package main

import (
	"fmt"
)

func main () {
	var a [5]int
	a[4]=99
	fmt.Println("Set:", a)

	b := [5]int{1, 2, 3, 4, 5}

	for i := range len(b) {
		fmt.Println(b[i])
	}

	c := [...]string{"JavaScript", "GOLang", "Java", "Mobile Programming"}
	for i := range len(c) {
		fmt.Println(c[i])
	}
	d := [...]int{100, 200, 3: 400, 500}
	for i := range len(d) {
		fmt.Println(d[i])
	}
	e := [6]int{1,2,3: 500, 5:11}
	for i := range len(e) {
		fmt.Println(e[i])
	}


}