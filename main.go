package main

import (
	"assignment1/library"
	"fmt"
)

func main() {
	book := library.Book{
		ID:         "1",
		Tittle:     "Cool Book",
		Author:     "Someone",
		IsBorrowed: false,
	}
	lib := library.NewLibrary()
	err := lib.AddBook(book)
	fmt.Println(lib, book, err)
	err = lib.BorrowBook(book.ID)
	fmt.Println(lib, book, err)
	err = lib.BorrowBook(book.ID)
	fmt.Println(lib, book, err)
	err = lib.ReturnBook(book.ID)
	fmt.Println(lib, book, err)
	err = lib.ReturnBook(book.ID)
	fmt.Println(lib, book, err)
}
