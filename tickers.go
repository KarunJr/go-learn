package main

import (
	"fmt"
	"time"
)

func main() {
	ticker := time.NewTicker(2 * time.Second)
	done := make(chan bool)
	// for i := 0; i < 5; i++ {
	// 	<- ticker.C
	// 	fmt.Println("Run")
	// }

	go func() {
		for {
			select {
			case <- done:
				return
			case t := <-ticker.C: 
				fmt.Println("Ticked at: ", t)
			}
		}
	}()

	time.Sleep(20 * time.Second)
	ticker.Stop()
	done <- true
	fmt.Println("All done")
}