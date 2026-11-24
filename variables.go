package main

import "fmt"

func main() {
	var a,b = 1,2
	var c int = 12
	mark := 58.122
	age := 39
	fmt.Println(a, b, c)
	fmt.Println(c)
	var karun string = "Kamala"
	fmt.Printf("My mother name is %s and her age is %.d\n", karun, c);
	kamala := "Ghimire"
	fmt.Printf("Data type of kamala is %T\n", kamala);

	var father, mother, son, daughter string = "Gokarna", "Kamala", "Karun", "Karuna"
	fmt.Printf("MY father name is %s, my mother name is %s, my name is %s, and my sister name is %s. Lets combine my father and mother name %s\n. My father age is %d. I got the %.1f mark in GO_Lang", father, mother, son, daughter, father+mother, age, mark);
}