package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("starting")

	defer fmt.Println("closed successfully")
	
	os.Exit(0)
}