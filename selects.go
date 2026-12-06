package main

import (
	"fmt"
	"time"
)

func pizza(msg chan <- string) {
	fmt.Println("pizza is ready")	
	time.Sleep(1 * time.Second)
	msg <- "one"
}

func burger(msg chan <- string) {
	fmt.Println("burger is ready")
	time.Sleep(2 * time.Second)
	msg <- "two"
}

func main() {
	c1 := make(chan string)
	c2 := make(chan string)

	go pizza(c1)
	go burger(c2)

	for range 2 {
		select {
		case msg1 := <- c1:
			fmt.Println("received: ", msg1)
		case msg2 := <- c2:
			fmt.Println("received: ", msg2)
		}
	}

}