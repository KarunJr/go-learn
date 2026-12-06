package main

import (
	"fmt"
	// "sync"
	"time"
)

// func worker(i int, done chan bool) {
// 	fmt.Println("Worker", i, "start the job")
// 	time.Sleep(5 * time.Second)
// 	fmt.Println("Worker", i, "finish the job")

// 	done <- true
// }

func download(done chan bool) {
	fmt.Print("Downloading...")
	time.Sleep(time.Second)
	fmt.Println("done")	

	done <- true
}
func fetchAPI(done chan <- bool) {
	fmt.Print("Downloading...")
	time.Sleep(time.Second)
	fmt.Println("done")	

	done <- true
}

func main() {
	var workerFinishChannel = make(chan bool, 3)
	// var wg sync.WaitGroup

	// for i := range 3 {
	// 	// wg.Add(1)

	// 	go func(i int) {
	// 		// defer wg.Done()
	// 		worker(i, workerFinishChannel)
	// 	}(i)
	// }

	// for range 3 {
	// 	<-workerFinishChannel
	// }

	// wg.Wait()

	go download(workerFinishChannel)
	
	<- workerFinishChannel
}