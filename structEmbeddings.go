package main

import "fmt"

type User struct {
	name string
	phone string
	Address
}

type Address struct {
	pAddress string
	pCity string
	tAddress string
	tCity string
}

func (a *Address) fullPermanentAddress() string {
	return "Permanent Address: " +	a.pCity + ", " + a.pAddress
}
func (a *Address) fullTempAddress() string {
	return "Temporary Address: " +	a.tCity + ", " + a.tAddress
}

func main (){
	userA := User{name: "Karun Ghimire", phone: "9767249822", pAddress: "Banepa", pCity: "Kavrepalanchok", tAddress: "New Baneshwor", tCity: "Kathmnadu", }
	userB := User{name: "Karun Ghimire", phone: "9767249822"}

	fmt.Println(userA)
	fmt.Println(userB)
	fmt.Println(userA.fullPermanentAddress())
	fmt.Println(userA.fullTempAddress())	
}



