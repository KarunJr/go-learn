package main

import (
	"fmt"
	"cmp"
	"slices"
)

func main() {
	words := []string{"Kamala", "fly", "fl"}

	lenCmp := func(a string, b string) int{
		return cmp.Compare(len(a), len(b))
	}

	slices.SortFunc(words, lenCmp)

	fmt.Println(words)

	type Person struct {
		name string
		age int
	}
	people := []Person {
		{name: "Karun", age: 24},
		{name: "Kamala", age: 8},
		{name: "Karuna", age: 12},
	}
	fmt.Println(people)

	slices.SortFunc(people, func(a Person, b Person) int{
		return cmp.Compare(b.age, a.age)
		// return cmp.Compare(a.age, b.age)
	})
	fmt.Println(people)
}