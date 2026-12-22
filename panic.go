package main

import (
	"os"
	"path/filepath"
)

func main() {
	// panic("Problem")

	path := filepath.Join(os.TempDir(), "file")
	_, err := os.Create(path)

	if err != nil {
		panic(err)
	}
}