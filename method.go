package main

import "fmt"

type Rect struct {
	height int
	width int
}

func newRect(height int, width int) *Rect{
	return &Rect{height: height, width: width}	
}

func (rect *Rect) calcArea() int {
	return rect.height * rect.width
}

func (rect Rect) calcPerim() int {
	return 2*rect.width + 2*rect.height
}

func main(){
	rectangle := newRect(100, 200)
	fmt.Println(rectangle.calcArea());
	
	fmt.Println(rectangle.calcPerim())
}