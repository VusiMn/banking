package dto

import (
	"math"
	"strings"

	"github.com/vusimn/banking-lib/errs"
)

type NewTransactionRequest struct {
	TransactionType string  `json:"transaction_type"`
	Amount          float64 `json:"amount"`
}

func (r NewTransactionRequest) Validate() *errs.AppError {
	transactionType := strings.ToLower(strings.TrimSpace(r.TransactionType))
	if transactionType != "withdrawal" && transactionType != "deposit" {
		return errs.NewValidationError("Transaction type should be withdrawal or deposit")
	}
	if r.Amount < 0 || math.IsNaN(r.Amount) || math.IsInf(r.Amount, 0) {
		return errs.NewValidationError("Transaction amount cannot be negative")
	}
	return nil
}
