package main

import (
	"fmt"
)

func main() {
	message := make(chan string)
	signal := make(chan string)
	select {
	case res := <- message:
		fmt.Println(res)
	default:
		fmt.Println("No receiver")
	}

	msg := "Signal send"
	select {
	case signal <- msg:
		fmt.Println("sent message:", msg)
	default:
		fmt.Println("no signal send")
	}

	select {
	case msg := <- message:
		fmt.Println("Received message:", msg)
	case sig := <- signal:
		fmt.Println("Received signal:", sig)
	default:
		fmt.Println("No acitivity")
	}
}