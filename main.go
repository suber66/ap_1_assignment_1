package main

import (
	"assignment1/library"
	"assignment1/shapes"
	"fmt"
)

func main() {
	book := library.Book{
		ID:         "1",
		Tittle:     "Cool Book",
		Author:     "Someone",
		IsBorrowed: false,
	}
	book_2 := library.Book{
		ID:         "2",
		Tittle:     "Another Book",
		Author:     "Someone",
		IsBorrowed: false,
	}
	lib := library.NewLibrary()
	err := lib.AddBook(book)
	err = lib.AddBook(book_2)
	fmt.Println(lib, book, err)

	var r, c, s, t shapes.Shape
	r = shapes.Rectangle{
		Width:  4.0,
		Height: 8.0,
	}
	c = shapes.Circle{
		Radius: 3.0,
	}
	s = shapes.Square{
		Side: 4.0,
	}
	t = shapes.Triangle{
		SideA: 3.0,
		SideB: 4.0,
		SideC: 5.0,
	}
	fmt.Println("Rectangle:", r.Area(), r.Perimeter())
	fmt.Println("Circle:", c.Area(), c.Perimeter())
	fmt.Println("Square:", s.Area(), s.Perimeter())
	fmt.Println("Triangle:", t.Area(), t.Perimeter())
}
