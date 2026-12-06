package main 

import (
	"fmt"
	"time"
)

func f(message string) {

	for i := range 3 {
		fmt.Println(message, i)		
	}
}

func main() {
	f("hello")

	go f("goroutine")

	go func(msg string){
		for i := range 3 {
			fmt.Println(msg, ":", i)
		}
	}("direct")

	time.Sleep(5 * time.Second)
	fmt.Println("Finished Main")
}