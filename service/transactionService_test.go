package service

import (
	"testing"
	"time"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking-lib/errs"
	domainMocks "github.com/vusimn/banking/mocks/domain"
	"go.uber.org/mock/gomock"
)

func TestNewTransactionMapsResponseAndNormalizesType(t *testing.T) {
	// Arrange
	transactionDate := time.Date(2026, time.December, 16, 15, 20, 0, 0, time.UTC)
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().FindBy("3002").Return(&domain.Account{AccountId: "3002", CustomerId: "2001"}, nil).Times(1)
	repository.EXPECT().SaveTransaction(domain.Transaction{
		CustomerId:      "2001",
		AccountId:       "3002",
		Amount:          25,
		TransactionType: "deposit",
	}).Return(&domain.Transaction{
		TransactionId:   "31",
		AccountId:       "3002",
		NewBalance:      125,
		TransactionType: "deposit",
		TransactionDate: transactionDate,
	}, nil).Times(1)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: " DEPOSIT ", Amount: 25})

	// Assert
	if err != nil {
		t.Fatalf("NewTransaction returned unexpected error: %v", err)
	}
	if response == nil {
		t.Fatal("NewTransaction returned nil response without an error")
	}
	if response.TransactionId != "31" || response.AccountId != "3002" || response.NewBalance != 125 || response.TransactionType != "deposit" || !response.TransactionDate.Equal(transactionDate) {
		t.Errorf("response = %+v, want transaction ID 31, account ID 3002, balance 125, deposit type, and transaction date %s", response, transactionDate)
	}
}

func TestNewTransactionRejectsAccountOwnedByAnotherCustomer(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().FindBy("3002").Return(&domain.Account{AccountId: "3002", CustomerId: "9999"}, nil).Times(1)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err == nil || err.Code != 404 {
		t.Errorf("error = %v, want not found error with status 404", err)
	}
}

func TestNewTransactionRejectsMissingAccount(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().FindBy("3002").Return(nil, nil).Times(1)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err == nil || err.Code != 404 {
		t.Errorf("error = %v, want not found error with status 404", err)
	}
}

func TestNewTransactionPropagatesFindByError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	wantErr := errs.NewUnexpectedError("account lookup failed")
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().FindBy("3002").Return(nil, wantErr).Times(1)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "deposit", Amount: 25})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}

func TestNewTransactionRejectsInvalidRequestBeforeRepositoryCall(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockAccountRepository(ctrl)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "transfer", Amount: -10})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err == nil || err.Code != 422 {
		t.Errorf("error = %v, want validation error with status 422", err)
	}
}

func TestNewTransactionPropagatesRepositoryError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	wantErr := errs.NewUnexpectedError("database failure")
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().FindBy("3002").Return(&domain.Account{AccountId: "3002", CustomerId: "2001"}, nil).Times(1)
	repository.EXPECT().SaveTransaction(domain.Transaction{
		CustomerId:      "2001",
		AccountId:       "3002",
		Amount:          10,
		TransactionType: "withdrawal",
	}).Return(nil, wantErr).Times(1)
	service := NewTransactionService(repository)

	// Act
	response, err := service.NewTransaction("2001", "3002", dto.NewTransactionRequest{TransactionType: "withdrawal", Amount: 10})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
