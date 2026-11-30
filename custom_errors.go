package main

import (
	"fmt"
	"errors"
)

type argError struct {
	arg int
	msg string
}

func (e *argError) Error() string {
	return fmt.Sprintf("%d -> %s", e.arg, e.msg)
}

func f(arg int) (int, error) {
	if(arg == 42) {
		return arg, &argError{arg, "can't work with it"}
	}
	return 1, nil
}

func main() {
	_, err := f(42)

	if ae, ok := errors.AsType[*argError](err); ok {
		fmt.Println(ae.arg)
		fmt.Println(ae.msg)
	} else {
        fmt.Println("err doesn't match argError")
    }
}