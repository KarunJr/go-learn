package main

import (
	"fmt"
	"net/http"
	"bufio"
	"encoding/json"
)

func main() {
	resp, err := http.Get("https://jsonplaceholder.typicode.com/posts/1")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println(resp);
	fmt.Println("Response status", resp.Status)

	var users map[string]interface{}

	err = json.NewDecoder(resp.Body).Decode(&users)
	if err != nil {
		panic(err)
	}
	fmt.Println(users)

	localresp, err := http.Get("http://localhost:8090/hello")
	if err != nil {
		panic(err)
	}
	defer localresp.Body.Close()

	// var response map[string]

	// err = json.NewDecoder(localresp.Body).Decode()
	buf := bufio.NewScanner(localresp.Body)
	for i := 0; buf.Scan() && i < 5; i++ {
		fmt.Println(buf.Text())
	}
	

	if err := buf.Err(); err != nil {
		panic(err)
	}
}