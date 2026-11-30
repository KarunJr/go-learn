package main

import (
	"fmt"
	"errors"
)

func makeTea(arg int) (int, error) {
	if(arg == 10) {
		return 0, errors.New("Cant make tea")
	}

	return 1, nil
}

var ErrOutOfTea = errors.New("Chiyapati sakeko xa")
var ErrPower = errors.New("batti xaina")

func chiyaXa(arg int) error {
	if(arg == 2) {
		return ErrOutOfTea;
	} else if (arg == 4) {
		return fmt.Errorf("making tea: %w", ErrPower)
	}

	return nil
}

func main () {
	for _, val := range []int{5,10,15,10} {
		if r, e := makeTea(val); e != nil {
			fmt.Println("Failed: ", e)
		} else {
			fmt.Println("Succeed: ", r, e)
		}
	}


	for i := range 5 {
		if err := chiyaXa(i); err != nil {
			if errors.Is(err, ErrOutOfTea){
				fmt.Println("Chiyapati kinera aaau")
			} else if errors.Is(err, ErrPower) {
				fmt.Println(err)
			} else {
				fmt.Errorf("Unknown error %s\n", err)
			}
			continue;
		}
		fmt.Println("Chiya ready vayo");
	}
}