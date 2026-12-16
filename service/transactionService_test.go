package service

import (
	"testing"
	"time"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/errs"
)

type accountRepositoryMock struct {
	transaction domain.Transaction
	result      *domain.Transaction
	err         *errs.AppError
	calls       int
	account     *domain.Account
	findByErr   *errs.AppError
	findByID    string
	findByCalls int
}

func (r *accountRepositoryMock) Save(domain.Account) (*domain.Account, *errs.AppError) {
	return nil, nil
}

func (r *accountRepositoryMock) SaveTransaction(transaction domain.Transaction) (*domain.Transaction, *errs.AppError) {
	r.calls++
	r.transaction = transaction
	return r.result, r.err
}

func (r *accountRepositoryMock) FindBy(accountId string) (*domain.Account, *errs.AppError) {
	r.findByCalls++
	r.findByID = accountId
	return r.account, r.findByErr
}

func TestNewTransactionMapsResponseAndNormalizesType(t *testing.T) {
	transactionDate := time.Date(2026, time.December, 16, 15, 20, 0, 0, time.UTC)
	repository := &accountRepositoryMock{
		account: &domain.Account{AccountId: "3002", CustomerId: "2001"},
		result: &domain.Transaction{
			TransactionId:   "31",
			AccountId:       "3002",
			NewBalance:      125,
			TransactionType: "deposit",
			TransactionDate: transactionDate,
		},
	}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: " DEPOSIT ", Amount: 25})

	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if repository.calls != 1 || repository.transaction.CustomerId != "2001" || repository.transaction.AccountId != "3002" {
		t.Errorf("repository transaction = %+v, calls %d", repository.transaction, repository.calls)
	}
	if repository.findByCalls != 1 || repository.findByID != "3002" {
		t.Errorf("FindBy call = %q, calls %d; want account ID 3002 once", repository.findByID, repository.findByCalls)
	}
	if repository.transaction.TransactionType != "deposit" || repository.transaction.Amount != 25 {
		t.Errorf("repository transaction = %q %.2f, want deposit 25", repository.transaction.TransactionType, repository.transaction.Amount)
	}
	if response.TransactionId != "31" || response.AccountId != "3002" || response.NewBalance != 125 || response.TransactionType != "deposit" || !response.TransactionDate.Equal(transactionDate) {
		t.Errorf("response = %+v, want transaction ID 31, account ID 3002, balance 125, deposit type, and transaction date %s", response, transactionDate)
	}
}

func TestNewTransactionRejectsAccountOwnedByAnotherCustomer(t *testing.T) {
	repository := &accountRepositoryMock{account: &domain.Account{AccountId: "3002", CustomerId: "9999"}}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25})

	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err == nil || err.Code != 404 {
		t.Errorf("error = %v, want not found error with status 404", err)
	}
	if repository.calls != 0 {
		t.Errorf("SaveTransaction calls = %d, want 0 for another customer's account", repository.calls)
	}
}

func TestNewTransactionPropagatesFindByError(t *testing.T) {
	wantErr := errs.NewUnexpectedError("account lookup failed")
	repository := &accountRepositoryMock{findByErr: wantErr}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25})

	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
	if repository.calls != 0 {
		t.Errorf("SaveTransaction calls = %d, want 0 after FindBy error", repository.calls)
	}
}

func TestNewTransactionRejectsInvalidRequestBeforeRepositoryCall(t *testing.T) {
	repository := &accountRepositoryMock{}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "transfer", Amount: -10})

	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err == nil || err.Code != 422 {
		t.Errorf("error = %v, want validation error with status 422", err)
	}
	if repository.calls != 0 {
		t.Errorf("repository calls = %d, want 0 for invalid request", repository.calls)
	}
}

func TestNewTransactionPropagatesRepositoryError(t *testing.T) {
	wantErr := errs.NewUnexpectedError("database failure")
	repository := &accountRepositoryMock{
		account: &domain.Account{AccountId: "3002", CustomerId: "2001"},
		err:     wantErr,
	}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "withdrawal", Amount: 10})

	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
