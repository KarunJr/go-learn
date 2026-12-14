package main

import (
	"fmt"
	"sync"
)

type Container struct {
	mu sync.Mutex
	counters map[string]int
}

func (c *Container) inc(name string) {
	defer c.mu.Unlock()
	c.mu.Lock()

	c.counters[name]++
}

func main() {
	var wg sync.WaitGroup

	c := Container {
		counters: map[string]int {"a": 0, "b": 0},
	}

	doIncrement := func(name string, n int){
		for range n {
			c.inc(name)
		}
	}

	wg.Go(func() {
		doIncrement("a", 1000)
	})
	wg.Go(func() {
		doIncrement("a", 2000)
	})
	wg.Go(func() {
		doIncrement("b", 1000)
	})

	wg.Wait()
	fmt.Println(c.counters)


	var newmu sync.Mutex
	var newwg sync.WaitGroup
	num := 0
	for range 50 {
		newwg.Go(func () {
			for range 1000 {
				newmu.Lock()
				num++
				newmu.Unlock()
			}
		})
	}
	newwg.Wait()
	fmt.Println(num)
}