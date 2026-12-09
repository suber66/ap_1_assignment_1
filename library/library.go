package library

import "errors"

//L1
type Book struct {
	ID         string
	Tittle     string
	Author     string
	IsBorrowed bool
}

//L2
type Library struct {
	Books map[string]Book
}

func NewLibrary() *Library {
	var lib *Library = &Library{
		Books: make(map[string]Book),
	}
	return lib
}

//L3
func (lib *Library) AddBook(b Book) error {
	_, ok := lib.Books[b.ID]
	if ok {
		return errors.New("Book already in library")
	}
	lib.Books[b.ID] = b
	return nil
}

//L4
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

//L5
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

//L6
func (lib *Library) ListAvailableBooks() []Book {
	var books []Book
	for _, book := range lib.Books {
		if !book.IsBorrowed {
			books = append(books, book)
		}
	}
	return books
}
