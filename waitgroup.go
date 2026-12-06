package main

import (
	"fmt"
	"time"
	"sync"
)

func worker (i int) {
	fmt.Println("Worker", i, " started job")


	time.Sleep(5 * time.Second)

	fmt.Println("Worker", i, " finished job")
}

func main() {

	var wg sync.WaitGroup

	for i := range 3 {
		wg.Add(1)

		go func() {
			defer wg.Done()
			worker(i)
		}()
	}

	wg.Wait()
}