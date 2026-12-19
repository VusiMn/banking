package domain

import (
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking-lib/errs"
)

type Account struct {
	AccountId   string  `db:"account_id"`
	CustomerId  string  `db:"customer_id"`
	OpeningDate string  `db:"opening_date"`
	AccountType string  `db:"account_type"`
	Amount      float64 `db:"amount"`
	Status      string  `db:"status"`
}

func (a Account) ToNewAccountResponseDto() dto.NewAccountResponse {
	return dto.NewAccountResponse{AccountId: a.AccountId}
}

func (a Account) canWithdrawal(amount float64) bool {
	return a.Amount >= amount
}

//go:generate mockgen -destination=../mocks/domain/mockAccountRepository.go -package=domain github.com/vusimn/banking/domain AccountRepository
type AccountRepository interface {
	Save(account Account) (*Account, *errs.AppError)
	SaveTransaction(transaction Transaction) (*Transaction, *errs.AppError)
	FindBy(accountId string) (*Account, *errs.AppError)
}
