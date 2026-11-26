package main
import (
	"fmt"
)

/*
For Loop: It execute the program based on the condition, range.
Until the condition is satisfied it run the set of for-block
*/

func main() {
	i := 1

	for i <= 3 {
		fmt.Println(i)
		i += 1
	}

	for i := range 3 {
		fmt.Printf("Range: %d\n", i)
	}

	for j := 0; j < 15; j++ {
		fmt.Printf("Value %d\n", j)
	}

	for n := range 10 {
		if n % 2 == 0 {
			continue
		}
		fmt.Println(n)
	}
}