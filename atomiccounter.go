package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func main() {
	var num atomic.Int64

	var wg sync.WaitGroup
	
	// Here we use normal int to increment the value it fail, as the result should be 50000 our code give the output 41635. So we need to use atomic to use the share variable and perform the operations.
	/*
	num := 1;
	wg.Add(50)
	for range 50 {
		go func() {
			defer wg.Done()
			for range 1000 {
				num++
			}
		}()
	}*/

	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				num.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Println(num.Load())
}