package main

import (
	"fmt"
	"time"
)

func main() {
	c1 := make(chan string, 1)

	go func(){
		time.Sleep(3 * time.Second)
		c1 <- "result 1"
	}()


	select {
	case res := <-c1:
		fmt.Println(res)
	case <- time.After(1 * time.Second):
		fmt.Println("Timeout")
	}

	c2 := make(chan string, 1)
	go func(){
		c2 <- "data fetched 2nd time. Succeed"
	}()

	select {
	case res := <-c2:
		fmt.Println(res)
	case <- time.After(1 * time.Second):
		fmt.Println("Timeout")
	}
}