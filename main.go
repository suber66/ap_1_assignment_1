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
	book_2 := library.Book{
		ID:         "2",
		Tittle:     "Another Book",
		Author:     "Someone",
		IsBorrowed: false,
	}
	lib := library.NewLibrary()
	err := lib.AddBook(book)
	fmt.Println(lib, book, err)
	err = lib.AddBook(book_2)
	fmt.Println(lib, book_2, err)
	fmt.Println(lib.ListAvailableBooks())
	err = lib.BorrowBook(book.ID)
	fmt.Println(lib.ListAvailableBooks())
	err = lib.ReturnBook(book.ID)
	fmt.Println(lib.ListAvailableBooks())
	lib.Console()
	lib.Console()
}
