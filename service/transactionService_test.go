package service

import (
	"testing"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/errs"
)

type transactionRepositoryMock struct {
	transactionType string
	amount          float64
	customerId      string
	accountId       string
	transaction     *domain.Transaction
	err             *errs.AppError
	calls           int
}

func (r *transactionRepositoryMock) CreateTransaction(customerId, accountId, transactionType string, amount float64) (*domain.Transaction, *errs.AppError) {
	r.calls++
	r.customerId = customerId
	r.accountId = accountId
	r.transactionType = transactionType
	r.amount = amount
	return r.transaction, r.err
}

func TestNewTransactionMapsResponseAndNormalizesType(t *testing.T) {
	repository := &transactionRepositoryMock{transaction: &domain.Transaction{TransactionId: "31", Balance: 125}}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: " DEPOSIT ", Amount: 25})

	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if repository.calls != 1 || repository.customerId != "2001" || repository.accountId != "3002" {
		t.Errorf("repository call = customer %q, account %q, calls %d", repository.customerId, repository.accountId, repository.calls)
	}
	if repository.transactionType != "deposit" || repository.amount != 25 {
		t.Errorf("repository transaction = %q %.2f, want deposit 25", repository.transactionType, repository.amount)
	}
	if response.TransactionId != "31" || response.Balance != 125 {
		t.Errorf("response = %+v, want transaction ID 31 and balance 125", response)
	}
}

func TestNewTransactionRejectsInvalidRequestBeforeRepositoryCall(t *testing.T) {
	repository := &transactionRepositoryMock{}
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
	repository := &transactionRepositoryMock{err: wantErr}
	service := NewTransactionService(repository)

	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "withdrawal", Amount: 10})

	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
