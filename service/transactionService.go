package service

import (
	"strings"

	"github.com/vusimn/banking/domain"
	"github.com/vusimn/banking/dto"
	"github.com/vusimn/banking/errs"
)

type Transaction interface {
	NewTransaction(customerId, accountId string, request dto.NewTransactionRequest) (*dto.TransactionResponse, *errs.AppError)
}

type DefaultTransactionService struct {
	repo domain.TransactionRepository
}

func (s DefaultTransactionService) NewTransaction(customerId, accountId string, request dto.NewTransactionRequest) (*dto.TransactionResponse, *errs.AppError) {
	if err := request.Validate(); err != nil {
		return nil, err
	}

	transaction, err := s.repo.CreateTransaction(customerId, accountId, strings.ToLower(strings.TrimSpace(request.TransactionType)), request.Amount)
	if err != nil {
		return nil, err
	}

	return &dto.TransactionResponse{
		TransactionId: transaction.TransactionId,
		Balance:       transaction.Balance,
	}, nil
}

func NewTransactionService(repo domain.TransactionRepository) DefaultTransactionService {
	return DefaultTransactionService{repo: repo}
}
