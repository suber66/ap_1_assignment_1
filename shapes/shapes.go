package shapes

import "math"

//S1
type Shape interface {
	Area() float64
	Perimeter() float64
}

//S2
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
