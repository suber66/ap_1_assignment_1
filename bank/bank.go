package bank

import (
	"errors"
	"fmt"
	"strconv"
)

// B1
type BankAccount struct {
	AccountNumber, HolderName string
	Balance                   float64
	Transactions              []string
}

// B2
func (account *BankAccount) Deposit(amount float64) error {
	if amount <= 0.0 {
		return errors.New("amount must be greater than 0")
	}
	account.Transactions = append(account.Transactions, "+"+strconv.FormatFloat(amount, 'f', -1, 64)+"$")
	account.Balance += amount
	return nil
}

// B3
func (account *BankAccount) Withdraw(amount float64) error {
	if amount < 0.0 {
		return errors.New("amount must be greater than 0")
	}
	if account.Balance < amount {
		return errors.New("amount must be no more than balance")
	}
	account.Transactions = append(account.Transactions, "-"+strconv.FormatFloat(amount, 'f', -1, 64)+"$")
	account.Balance -= amount
	return nil
}

// B4
func (account BankAccount) GetBalance() float64 {
	return account.Balance
}

// B6
func (account *BankAccount) Console() {
	run := true
	for run {
		var input int
		fmt.Println("1.Deposit 2.Withdraw 3.Balance 4.Transaction history 0.Back")
		fmt.Print("> ")
		fmt.Scanln(&input)
		switch input {
		case 1:
			var amount float64
			fmt.Print("amount:")
			fmt.Scanln(&amount)
			err := account.Deposit(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Deposited", amount, "$")
			}
		case 2:
			var amount float64
			fmt.Print("amount:")
			fmt.Scanln(&amount)
			err := account.Withdraw(amount)
			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Withdraw", amount, "$")
			}
		case 3:
			fmt.Println("Balance:", account.GetBalance(), "$")
		case 4:
			for _, value := range account.Transactions {
				fmt.Println(value)
			}
		case 0:
			fmt.Println("Back")
			run = false
		default:
			fmt.Println("Wrong input")
		}
	}
}
