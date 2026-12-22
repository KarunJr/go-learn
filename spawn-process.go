package main

import (
	"fmt"
	"os/exec"
)


func main() {
	datecmd := exec.Command("date")
	dateOutput, err := datecmd.Output()

	if err != nil {
		panic(err)
	}
	fmt.Println(string(dateOutput));

	cmd := exec.Command("pwd")
	op, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	fmt.Print(string(op))
	
	cmd2 := exec.Command("go", "run", "sorts.go")
	op2, err := cmd2.Output();
	if err != nil {
		panic(err)
	}
	fmt.Print(string(op2))
}
