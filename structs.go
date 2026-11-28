package main

import "fmt"

type Person struct {
	name string
	age int
}

func newPerson(name string, age int) *Person{
	return &Person{name: name, age: age}
}

func updateAge(person *Person, age int){
	person.age = age
}

func main () {
	karun := newPerson("Karun Ghimire", 49)
	fmt.Println(karun)
	updateAge(karun, 21)
	fmt.Println(karun)

	personMap := map[string]Person {
		"UserA": {
			name: "Karun Ghimire",
			age: 18,
		},
		"UserB": {
			name: "Karuna Ghimire",
			age: 22,
		},
	}

	for key, value := range personMap {
		fmt.Println(key, "->", value)
	}
}