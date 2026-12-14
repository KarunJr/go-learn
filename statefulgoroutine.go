package main

import (
	"fmt"
	"math/rand"
	"sync/atomic"
	"time"
)

type readOP struct {
	key int
	resp chan int
}

type writeOP struct {
	key int
	value int
	resp chan bool
}

func main() {
	var readOps atomic.Uint64
	var writeOps atomic.Uint64

	reads := make(chan readOP)
	writes := make(chan writeOP)
	
	go func () {
		var state = make(map[int]int)
		for {
			select {
			case read := <- reads:
				read.resp <- state[read.key]
			case write := <- writes:
				state[write.key] = write.value
				write.resp <- true
			}
		}
	}()

	for range 100 {
		go func() {
			for {
				read := readOP {key: rand.Intn(5), resp: make(chan int)}
				reads <- read
				<- read.resp
				readOps.Add(1)
				time.Sleep(time.Millisecond)
			}
		}()
	}

	for range 10 {
		go func() {
			for {
				write := writeOP {key: rand.Intn(5), value: rand.Intn(599), resp: make(chan bool)}
				writes <- write
				<- write.resp
				writeOps.Add(1)
				time.Sleep(time.Millisecond)
			}
		}()
	}
	
	time.Sleep(time.Second)
	fmt.Println("readOps: ", readOps.Load())
	fmt.Println("writeOps: ", writeOps.Load())
}