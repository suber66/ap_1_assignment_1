package bank

import (
	"errors"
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
	if amount < 0.0 {
		return errors.New("amount must be greater than 0")
	}
	account.Transactions = append(account.Transactions, "+"+strconv.FormatFloat(amount, 'f', -1, 64)+"$")
	account.Balance += amount
	return nil
}
