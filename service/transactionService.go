package service

import (
	"strings"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking-lib/errs"
)

type Transaction interface {
	NewTransaction(customerId, accountId string, request dto.NewTransactionRequest) (*dto.TransactionResponse, *errs.AppError)
}

//go:generate mockgen -destination=../mocks/service/mockTransactionService.go -package=service github.com/vusimn/banking/service Transaction

type DefaultTransactionService struct {
	repo domain.AccountRepository
}

func (s DefaultTransactionService) NewTransaction(customerId, accountId string, request dto.NewTransactionRequest) (*dto.TransactionResponse, *errs.AppError) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	account, err := s.repo.FindBy(accountId)
	if err != nil {
		return nil, err
	}
	if account == nil || account.CustomerId != customerId {
		return nil, errs.NewNotFoundError("account not found")
	}

	transaction, err := s.repo.SaveTransaction(domain.Transaction{
		CustomerId:      customerId,
		AccountId:       accountId,
		Amount:          request.Amount,
		TransactionType: strings.ToLower(strings.TrimSpace(request.TransactionType)),
	})
	if err != nil {
		return nil, err
	}

	return &dto.TransactionResponse{
		TransactionId:   transaction.TransactionId,
		AccountId:       transaction.AccountId,
		NewBalance:      transaction.NewBalance,
		TransactionType: transaction.TransactionType,
		TransactionDate: transaction.TransactionDate,
	}, nil
}

func NewTransactionService(repo domain.AccountRepository) DefaultTransactionService {
	return DefaultTransactionService{repo: repo}
}
