package main

import (
	"assignment1/bank"
	"assignment1/company"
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

	full_employee := company.FullTimeEmployee{
		ID:            1,
		Name:          "Bob",
		MonthlySalary: 15000.10,
	}
	part_employee := company.PartTimeEmployee{
		ID:          2,
		Name:        "Alex",
		HourlyRate:  120.3050,
		HoursWorked: 5,
	}
	company := company.NewCompany()
	fmt.Println(full_employee.GetDetails())
	fmt.Println(part_employee.GetDetails())
	fmt.Println(company.AddEmployee(full_employee.ID, full_employee))
	fmt.Println(company.AddEmployee(full_employee.ID, full_employee))
	fmt.Println(company.AddEmployee(part_employee.ID, part_employee))
	company.ListEmployees()

	account := bank.BankAccount{
		AccountNumber: "1",
		HolderName:    "Bob",
		Balance:       0.0,
		Transactions:  make([]string, 0),
	}
	fmt.Println(account)
	fmt.Println(account.Deposit(100.0))
	fmt.Println(account.Deposit(-100.0))
	fmt.Println(account.Deposit(150.0))
	fmt.Println(account.Withdraw(100))
	fmt.Println(account.Withdraw(2000))
	fmt.Println(account.Withdraw(-100))
	fmt.Println(account)
	fmt.Println(account.GetBalance())

}
