package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

func main() {
	fmt.Println("Before command exec")
	// cmd := exec.Cmd()
	path, err := exec.LookPath("go")
	if err != nil {
		panic(err)
	}
	fmt.Println("Path", path)
	// execErr := syscall.Exec("/bin/ls", []string{"ls", "-la"}, nil)

	environ := os.Environ();
	execErr := syscall.Exec(path, []string{"go", "run", "arrays.go"}, environ)
	if execErr != nil {
		panic(execErr)
	}

	fmt.Print("After command exec")
}