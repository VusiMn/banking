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

func TestNewAccountSavesAccountAndMapsResponse(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().Save(gomock.Any()).DoAndReturn(func(account domain.Account) (*domain.Account, *errs.AppError) {
		if account.AccountId != "" {
			t.Errorf("account ID = %q, want empty before saving", account.AccountId)
		}
		if account.CustomerId != "2001" || account.AccountType != "saving" || account.Amount != 5000 || account.Status != "1" {
			t.Errorf("account passed to repository = %+v, want customer 2001 saving account with amount 5000 and active status", account)
		}
		if _, err := time.Parse("2006-01-02 15:04:05", account.OpeningDate); err != nil {
			t.Errorf("opening date %q does not match expected format: %v", account.OpeningDate, err)
		}
		return &domain.Account{AccountId: "3002"}, nil
	}).Times(1)
	service := NewAccountService(repository)

	// Act
	response, err := service.NewAccount(dto.NewAccountRequest{CustomerId: "2001", AccountType: "saving", Amount: 5000})

	// Assert
	if err != nil {
		t.Fatalf("NewAccount returned unexpected error: %v", err)
	}
	if response == nil || response.AccountId != "3002" {
		t.Errorf("response = %+v, want account ID 3002", response)
	}
}

func TestNewAccountRejectsInvalidRequestBeforeRepositoryCall(t *testing.T) {
	for _, test := range []struct {
		name    string
		request dto.NewAccountRequest
	}{
		{name: "amount below minimum", request: dto.NewAccountRequest{CustomerId: "2001", AccountType: "saving", Amount: 4999}},
		{name: "unsupported account type", request: dto.NewAccountRequest{CustomerId: "2001", AccountType: "investment", Amount: 5000}},
	} {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			ctrl := gomock.NewController(t)
			repository := domainMocks.NewMockAccountRepository(ctrl)
			repository.EXPECT().Save(gomock.Any()).Times(0)
			service := NewAccountService(repository)

			// Act
			response, err := service.NewAccount(test.request)

			// Assert
			if response != nil {
				t.Errorf("response = %+v, want nil", response)
			}
			if err == nil || err.Code != 422 {
				t.Errorf("error = %v, want validation error with status 422", err)
			}
		})
	}
}

func TestNewAccountPropagatesRepositoryError(t *testing.T) {
	// Arrange
	ctrl := gomock.NewController(t)
	wantErr := errs.NewUnexpectedError("database failure")
	repository := domainMocks.NewMockAccountRepository(ctrl)
	repository.EXPECT().Save(gomock.Any()).Return(nil, wantErr).Times(1)
	service := NewAccountService(repository)

	// Act
	response, err := service.NewAccount(dto.NewAccountRequest{CustomerId: "2001", AccountType: "checking", Amount: 5000})

	// Assert
	if response != nil {
		t.Errorf("response = %+v, want nil", response)
	}
	if err != wantErr {
		t.Errorf("error = %v, want original error %v", err, wantErr)
	}
}
