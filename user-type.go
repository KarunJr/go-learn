package main

import "fmt"

type Header map[string][]string

func(h Header) Add(key string, value string) {
	h[key] = append(h[key], value)
}

func (h Header) AddMultiple(key string, value []string) {
	h[key] = append(h[key], value...)
}

func main() {
	header := make(Header)
	header.Add("Name", "Karun")
	header.Add("Age", "24")
	header.Add("Content-Type", "application/json")
	header.AddMultiple("Content-Type", []string{"text/json", "xml/json"})

	fmt.Println(header)
}