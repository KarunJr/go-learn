package main

import (
	"fmt"
)

func main () {
	s1 := []string{"Father"}

	s1 = append(s1, "Gokarna", "Kamala", "Karuna")

	for i := range s1 {
		fmt.Println(s1[i])
	}

	s2 := map[string]string{
		"Name": "Karun Ghimire",
		"Phone": "9840418283",
	}

	for key, values := range s2 {
		fmt.Println(key, "->", values)
	}
}