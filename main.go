package main

import (
	"fmt"

	"github.com/suber66/ap_1_assignment_1/bank"
	"github.com/suber66/ap_1_assignment_1/company"
	"github.com/suber66/ap_1_assignment_1/library"
	"github.com/suber66/ap_1_assignment_1/shapes"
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
	lib.AddBook(book)
	lib.AddBook(book_2)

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
	company.AddEmployee(full_employee.ID, full_employee)
	company.AddEmployee(part_employee.ID, part_employee)

	account := bank.BankAccount{
		AccountNumber: "1",
		HolderName:    "Bob",
		Balance:       0.0,
		Transactions:  make([]string, 0),
	}
	run := true
	for run {
		var input int
		fmt.Println("1.Library 2.Shapes 3.Company 4.Bank 0. Back")
		fmt.Print("> ")
		fmt.Scanln(&input)
		switch input {
		case 1:
			lib.Console()
		case 2:
			shapes.Console()
		case 3:
			company.ListEmployees()
		case 4:
			account.Console()
		case 0:
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}

}
