// package main

// import (
// 	"fmt"
// 	"time"
// 	"sync"
// )

// func worker (i int) {
// 	fmt.Println("Worker", i, " started job")


// 	time.Sleep(5 * time.Second)

// 	fmt.Println("Worker", i, " finished job")
// }

// func main() {

// 	var wg sync.WaitGroup

// 	for i := range 3 {
// 		wg.Add(1)

// 		go func() {
// 			defer wg.Done()
// 			worker(i)
// 		}()
// 	}

// 	wg.Wait()
// }

// Waitgroup 2

package main

import (
	"fmt"
	"time"
	"sync"
)

func worker(id int, jobs <- chan int, results chan <- int, wg *sync.WaitGroup) {
	defer wg.Done()

	for j := range jobs {
		fmt.Println("worker ", id, " started job", j)
		time.Sleep(time.Second)
		fmt.Println("worker ", id, " finished job", j)
		results <- j * 2
	}
}

func main() {
	NUM_JOBS := 5
	jobs := make(chan int, NUM_JOBS)
	results := make(chan int, NUM_JOBS)

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		wg.Add(1)

		go func() {
			worker(i, jobs, results, &wg)
		}()
	}

	for i := 1; i <= NUM_JOBS; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for i := range results {
		fmt.Println(i);
	}
}
