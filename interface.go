package main

import "fmt"

type shape interface {
	area() int
	perim() int
}

type square struct {
	length int
}

type rectangle struct {
	length, breadth int
}

func (s *square) area() int{
	return s.length	* s.length
}

func (s *square) perim() int {
	return 4*s.length
}

func (r *rectangle) area() int {
	return r.length * r.breadth
}
func (r *rectangle) perim() int {
	return 2*r.length + 2*r.breadth
}

func measure(s shape) {
	fmt.Println(s)
	fmt.Println(s.area())
	fmt.Println(s.perim())
}

func main () {
	sq := square{10}
	re := rectangle{30, 20}

	measure(&sq)
	measure(&re)
}