package main

import (
	"fmt"
	"time"
)

func worker(id int, jobs <- chan int, results chan <- int) {
	for j := range jobs {
		fmt.Println("Worker ", id, " started job ", j)
		time.Sleep(time.Second)
		fmt.Println("Worker ", id, " finished job", j)
		results <- j * 2
	}
}

func main() {
	NUM_JOBS := 5
	jobs := make(chan int, NUM_JOBS)
	results := make(chan int, NUM_JOBS)

	for i := 1; i <= 3; i++ {
		go worker(i, jobs, results)
	}

	for i := 1; i <= NUM_JOBS; i++ {
		jobs <- i;
	}
	close(jobs)

	for i := 1; i <= NUM_JOBS; i++ {
		// <- results
		fmt.Println(<- results)
	}
}