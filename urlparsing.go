package main 

import (
	"fmt"
	"net/url"
)

func main() {
	s := "https://www.youtube.com/search?q=what"

	url, err := url.Parse(s)
	if err != nil {
		panic(err)
	}
	fmt.Println(url.Scheme)
	fmt.Println(url.Host)
	fmt.Println(url.Path)
	fmt.Println(url.Fragment)

	byt := []byte("Hello world")
	fmt.Println(byt)
}