package main

import (
	"fmt"
	"log"
	"os"
	"bytes"
)

func main() {
	log.Println("User run the main fn")
	fmt.Println("Oops")

	log.SetFlags(log.LstdFlags | log.Lmicroseconds | log.Lshortfile)
	log.Println("This is called from where?")

	myLog := log.New(os.Stdout, "LOG:", log.LstdFlags | log.Lshortfile)
	myLog.Println("Click the button")

	var buf bytes.Buffer
	bufLog := log.New(&buf, "LOG: ", log.LstdFlags)
	bufLog.Println("Application started")
	fmt.Println(buf.String())


	x := 10
	p := &x
	p2 := &p
	fmt.Printf("%p", p)
	fmt.Printf("%p", p2)
}