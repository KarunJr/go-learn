package main

import (
	"fmt"
)

func createCounter () func() int {
	count := 0

	return func () int {
		count++
		return count
	}
}

func rateLimiter () func() string {
	apiHit := 0


	return func() string {
		if(apiHit < 2) {
			apiHit++
			return fmt.Sprintf("%d is valid", apiHit)
		} else {
			return "No you cant hit this api now"
		}
	}
}

func main () {
	counter := createCounter()

	fmt.Println(counter())
	fmt.Println(counter())

	userA := rateLimiter()
	fmt.Println(userA())
	fmt.Println(userA())
	fmt.Println(userA())
	fmt.Println(userA())
	userB := rateLimiter()
	fmt.Println(userB())
	fmt.Println(userB())
}