package domain

import "github.com/vusimn/banking/errs"

type Transaction struct {
	TransactionId string
	Balance       float64
}

type TransactionRepository interface {
	CreateTransaction(customerId, accountId, transactionType string, amount float64) (*Transaction, *errs.AppError)
}
