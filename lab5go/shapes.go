package main

import (
	"fmt"
	"math"
)


type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

type Rectangle struct {
	Width, Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

type Shape interface {
	Area() float64
}

func PrintAreas(shapes []Shape) {
	for i, s := range shapes {
		fmt.	Printf("Фигура %d: площадь = %.2f\n", i+1, s.Area())
	}
}