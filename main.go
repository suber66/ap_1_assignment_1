package main

import (
	"fmt"

	"github.com/suber66/ap_1_assignment_1/bank"
	"github.com/suber66/ap_1_assignment_1/company"
	"github.com/suber66/ap_1_assignment_1/library"
	"github.com/suber66/ap_1_assignment_1/shapes"
)

func main() {
	lib := library.NewLibrary()
	company := company.NewCompany()

	account := bank.BankAccount{
		AccountNumber: "1",
		HolderName:    "Dias",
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
			company.Console()
		case 4:
			account.Console()
		case 0:
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}

}
