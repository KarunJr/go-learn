package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	fmt.Println("Child process executing..")

	time.Sleep(10 * time.Second);

	os.Exit(0)
}