// package main

// import (
// 	"fmt"
// 	"time"
// )

// func main() {
// 	request := make(chan int, 5)

// 	for i := 1; i <= 5; i++{
// 		request <- i
// 	}
// 	close(request)

// 	limiter := time.Tick(200 * time.Millisecond)

// 	for req := range request {
// 		<- limiter
// 		fmt.Println("request ", req, " arrived at ", time.Now())
// 	}

// 	fmt.Println()
// 	fmt.Println()

// 	burstylimiter := make(chan time.Time, 3)

// 	for range 3 {
// 		burstylimiter <- time.Now()
// 	}

// 	go func() {
// 		for t := range time.Tick(200 * time.Millisecond) {
// 			burstylimiter <- t
// 		}
// 	}()

// 	burstyrequest := make(chan int, 5)
// 	for i := 1; i <= 5; i++ {
// 		burstyrequest <- i
// 	}
// 	close(burstyrequest)

// 	for req := range burstyrequest {
// 		<- burstylimiter
// 		fmt.Println("request ", req, " arrived at ", time.Now())
// 	}


// }

package main

import "fmt"

func main() {
	stop := make(chan struct{})

	go func() {
		<- stop
		fmt.Println("Go routine stopped")
	}()

	close(stop)
}