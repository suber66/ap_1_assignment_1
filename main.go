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

	shapes.Main()
}
