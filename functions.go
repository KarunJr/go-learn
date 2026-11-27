package main

import (
	"fmt"
)

var globalMap map[string]int = make(map[string]int)

func addInMap (key string, value int) {
	globalMap[key] = value
}

func deletFromMap (key string){
	if _, exist := globalMap[key]; exist{
		delete(globalMap, key)
	} else {
		fmt.Println("No key found!");
	}
}

func displayAll (mapName map[string]int) {
	fmt.Println(mapName)
}

func displayOne (key string) {
	if value, exist := globalMap[key]; exist{
		fmt.Println(value)
	} else {
		fmt.Println("No key found!");
	}
}

func main () {
	addInMap("Gokarna", 89)
	addInMap("Kamala", 76)
	addInMap("Karuna", 65)
	addInMap("Karun", 10)

	displayAll(globalMap)
	
	displayOne("Karuna")
	
	deletFromMap("Karun")
	displayOne("Karun")
	displayAll(globalMap)
}