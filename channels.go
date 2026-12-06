package main 

import (
	"fmt"
	// "time"
)

func channelReceiver (ch chan string) {
	msg := <- ch
	fmt.Println(msg)
}

// var count int

func main () {
	ch := make(chan string)

	go func (){
		ch <- "karun"
		go func(){
			fmt.Println("Hello inside inner goroutine")
		}()
		}()
		
	// go func() {
	// 	count = 35
	// }()
	// go func() {
	// 	count = 5
	// }()	
	go channelReceiver(ch)
	// fmt.Println(count)

	// time.Sleep(5 * time.Second)

}