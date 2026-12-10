package shapes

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
