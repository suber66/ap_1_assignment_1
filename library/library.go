package library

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
