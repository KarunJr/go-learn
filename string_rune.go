package main

import "fmt"

func main () {
	name := "नमस्ते"
	for _, char := range name {
		fmt.Println(string(char))
	}
}