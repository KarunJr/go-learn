package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcome to the text editor, type as long as you can...")

	for scanner.Scan() {
		text := scanner.Text()

		fmt.Println(strings.ToUpper(text))

	}
}