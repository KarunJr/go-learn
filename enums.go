package main

import "fmt"

type OrderStatus int

const (
	PENDING OrderStatus = iota
	DELIVERED
	CANCELLED
	FAILED
)

var orderEnums = map[OrderStatus]string {
	PENDING: "pending",
	DELIVERED: "delivered",
	CANCELLED: "cancelled",
	FAILED: "failed",
}

func (o OrderStatus) String() string {
	return orderEnums[o]
}

func main(){
	dE := displayEnums(FAILED)
	fmt.Println(dE)
}

func displayEnums(o OrderStatus) OrderStatus{
	switch o {
	case PENDING: 
		return PENDING
	case DELIVERED:
		return DELIVERED
	case CANCELLED:
		return CANCELLED
	default: 
		panic(fmt.Errorf("unknown status: %s", o)) 
	}
}