package shapes

import (
	"fmt"
	"math"
	"reflect"
)

// S1
type Shape interface {
	Area() float64
	Perimeter() float64
}

// S2
type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

type Square struct {
	Side float64
}

type Triangle struct {
	SideA float64
	SideB float64
	SideC float64
}

func (r Rectangle) Area() float64 {
	return r.Height * r.Width
}

func (r Rectangle) Perimeter() float64 {
	return 2.0 * (r.Height + r.Width)
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	return 2.0 * math.Pi * c.Radius
}

func (s Square) Area() float64 {
	return s.Side * s.Side
}

func (s Square) Perimeter() float64 {
	return 4.0 * s.Side
}

func (t Triangle) Area() float64 {
	half_p := t.Perimeter() / 2.0
	return math.Sqrt(half_p * (half_p - t.SideA) * (half_p - t.SideB) * (half_p - t.SideC))
}

func (t Triangle) Perimeter() float64 {
	return t.SideA + t.SideB + t.SideC
}

func Print(s Shape) {
	fmt.Print(reflect.TypeOf(s).Name())
	fmt.Printf(" area: %.2f", s.Area())
	fmt.Printf(" perimeter: %.2f", s.Perimeter())
	fmt.Println()
}

// S3
func Demo() {
	var shapes []Shape
	shapes = append(shapes,
		Rectangle{
			Width:  4.0,
			Height: 8.0,
		}, Circle{
			Radius: 1.0,
		}, Square{
			Side: 2.0,
		}, Triangle{
			SideA: 3.0,
			SideB: 4.0,
			SideC: 5.0,
		},
	)
	for _, shape := range shapes {
		Print(shape)
	}
}

// Console for main
func Console() {
	run := true
	var shapes []Shape
	for run {
		var input int
		fmt.Println("1.Rectangle 2.Circle 3.Square 4.Triangle 5.List shapes 0.Back")
		fmt.Print("> ")
		fmt.Scanln(&input)
		switch input {
		case 1:
			var width, height float64
			fmt.Print("Width: ")
			fmt.Scanln(&width)
			fmt.Print("Height: ")
			fmt.Scanln(&height)
			shapes = append(shapes, Rectangle{
				Width:  width,
				Height: height,
			})
			fmt.Println("Added rectangle")
		case 2:
			var radius float64
			fmt.Print("Radius: ")
			fmt.Scanln(&radius)
			shapes = append(shapes, Circle{
				Radius: radius,
			})
			fmt.Println("Added circle")
		case 3:
			var side float64
			fmt.Print("Side: ")
			fmt.Scanln(&side)
			shapes = append(shapes, Square{
				Side: side,
			})
			fmt.Println("Added square")
		case 4:
			var sideA, sideB, sideC float64
			fmt.Print("SideA: ")
			fmt.Scanln(&sideA)
			fmt.Print("SideB: ")
			fmt.Scanln(&sideB)
			fmt.Print("SideC: ")
			fmt.Scanln(&sideC)
			shapes = append(shapes, Triangle{
				SideA: sideA,
				SideB: sideB,
				SideC: sideC,
			})
			fmt.Println("Added triangle")
		case 5:
			for _, shape := range shapes {
				Print(shape)
			}
		case 0:
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}
}
