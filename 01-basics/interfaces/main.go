package main

import "fmt"

// Shape is the starting interface. Add more methods and implementations.
type Shape interface {
	Area() float64
}

type Square struct {
	Side float64
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func main() {
	var shape Shape = Square{Side: 3}
	fmt.Printf("starter area: %.2f\n", shape.Area())

	// TODO:
	// 1. Add Circle and Rectangle.
	// 2. Add Perimeter and Name to the interface.
	// 3. Sort a slice of shapes by area.
	// 4. Add a custom error and inspect it with errors.As.
}
