package main

import (
	"fmt"
	// "bytes"
	"encoding/json"
	"os"
)

/*
Marshal is used to convert Go code to Json
Unmarshal is used to convert Json to Go code
*/

type response1 struct {
	Page int
	Fruits []string
}

type response2 struct {
	Page int `json:page`
	Fruits []string `json:fruits`
}

func main() {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Resolved. \n Error: ", r)
		}
	}()

	bolB, _ := json.Marshal(true)
	fmt.Println(string(bolB));

	req1 := response1 {Page: 1, Fruits: []string{"Apple", "Banana", "cranberry",}}
	req2 := &response1 {Page: 1, Fruits: []string{"Apple", "Banana", "cranberry",}}

	res1, _ := json.Marshal(req1)
	fmt.Println(string(res1))
	res2, _ := json.Marshal(req2)
	fmt.Println(string(res2))

	// byt := []byte(`{"num": 100, "strs":["a", "b"]}`)

	var dat map[string]any

	// if err := json.Unmarshal(byt, &dat); err != nil {
	// 	panic(err);
	// }

	// fmt.Println(dat)

	err := json.NewDecoder(os.Stdin).Decode(&dat)
	if err != nil {
		panic(err)
	}
	fmt.Println(dat)
	// err := json.NewDecoder(bytes.NewReader(byt)).Decode(&dat)
	// if err != nil {
	// 	panic(err)
	// }
	// fmt.Println(dat)

	
	if err := json.NewEncoder(os.Stdout).Encode(req1); err != nil {
		panic(err)
	}
}