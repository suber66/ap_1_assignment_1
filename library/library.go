package library

import (
	"errors"
	"fmt"
)

// L1
type Book struct {
	ID         string
	Tittle     string
	Author     string
	IsBorrowed bool
}

// L2
type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	var lib *Library = &Library{
		Books: make(map[string]Book),
	}
	return lib
}

// L3
func (lib *Library) AddBook(b Book) error {
	_, ok := lib.Books[b.ID]
	if ok {
		return errors.New("Book already in library")
	}
	lib.Books[b.ID] = b
	return nil
}

// L4
func (lib *Library) BorrowBook(id string) error {
	book, ok := lib.Books[id]
	if !ok {
		return errors.New("Book doesn't exist")
	}
	if book.IsBorrowed {
		return errors.New("Book is already borrowed")
	}
	book.IsBorrowed = true
	lib.Books[id] = book
	return nil
}

// L5
func (lib *Library) ReturnBook(id string) error {
	book, ok := lib.Books[id]
	if !ok {
		return errors.New("Book doesn't exist")
	}
	if !book.IsBorrowed {
		return errors.New("Book is not borrowed")
	}
	book.IsBorrowed = false
	lib.Books[id] = book
	return nil
}

// L6
func (lib *Library) ListAvailableBooks() []Book {
	var books []Book
	for _, book := range lib.Books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}
	return books
}

// L7
func Console() {
	var run bool = true
	for run {
		var input int
		fmt.Println("1.Add book 2. Borrow 3. Return 4. List available 0. Back")
		fmt.Scan(&input)
		switch input {
		case 1:
			fmt.Println("Added")
		case 2:
			fmt.Println("Borrowed")
		case 3:
			fmt.Println("Returned")
		case 4:
			fmt.Println("Listed")
		case 0:
			fmt.Println("Back")
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}
}
