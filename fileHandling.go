package main

import (
	"fmt"
	"os"
	"io"
	"path/filepath"
	"bufio"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Resolved! \n Error: ", r)
		}
	}()

	path := filepath.Join(os.TempDir(), "file");
	file, err := os.Create(path)
	check(err)
	defer file.Close()

	write1 := []byte("Hello Go, nice to meet you!")
	writeError := os.WriteFile(path, write1, 0644)
	check(writeError)
	
	data, readError := os.ReadFile(path)
	check(readError)

	openF, openError := os.Open(path)
	check(openError)



	fmt.Println("What is the op-", string(data))

	read4 := bufio.NewReader(openF) 
	buf1, err := read4.ReadString('\n')
	// check(err)
	fmt.Printf("5 bytes: %s\n", buf1)


	write4 := bufio.NewWriter(file)
	buf2, err := write4.WriteString("Hello Karun, thanks!")

	if err != nil && err != io.EOF {
		panic(err)
	}
	
	fmt.Printf("wrote %d bytes\n", buf2)

	write4.Flush()
}