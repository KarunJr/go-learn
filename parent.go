package main

import (
	"fmt"
	"os/exec"
	"sync"
)

func main() {
	var wg sync.WaitGroup
	wg.Go(func(){
		cmd := exec.Command("go", "run", "child.go")

		op, err := cmd.Output()


	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			fmt.Println("Child code exited with stauts code", exitErr.ExitCode())
		} else {
			fmt.Println("Failed to execute child", err)
		}
	} else {
		fmt.Println(string(op))
		fmt.Println("Child code executed successfully")
	}
	})
	fmt.Println("Parent continues executing")
	wg.Wait()
}