package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println(time.Second)
	timer1 := time.NewTimer(2 * time.Second)
	<- timer1.C
	fmt.Println("Timer 1 started")
	
	timer2 := time.NewTimer(time.Second)

	go func() {
		<- timer2.C
		fmt.Println("Timer 2 started")
	}()

	timer2.Stop()
	fmt.Println("timer2 terminated")
}