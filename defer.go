package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	path := filepath.Join(os.TempDir(), "file")
	file := createFile(path)
	defer closeFile(file)
	writeFile(file)
}

func createFile(path string) *os.File{
	fmt.Println("creating")
	f, err := os.Create(path)
	if err != nil {
		panic(err)
	}
	return f
}

func writeFile(file *os.File) {
	fmt.Println("writing")
	fmt.Fprintln(file, "Hello World")
}

func closeFile(file *os.File) {
	fmt.Println("closing")
	err := file.Close()
	if err != nil {
		panic(err)
	}
}