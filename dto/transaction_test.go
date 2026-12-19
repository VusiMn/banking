package dto

import (
	"net/http"
	"testing"
)

// this is state based testing
func Test_should_return_err_when_transaction_type_is_not_deposit_or_withdrawal(t *testing.T) {
	//Arrange
	request := NewTransactionRequest{
		TransactionType: "invalid transaction type",
		Amount:          5000.00,
	}

	//Act
	appError := request.Validate()

	//Assert
	if appError.Message != "Transaction type should be withdrawal or deposit" {
		t.Error("Invalid message while testing transaction tyoe")
	}

	if appError.Code != http.StatusUnprocessableEntity {
		t.Error("Invalid code while testing transaction tyoe")
	}
}

func Test_should_return_err_when_amount_is_less_then_zero(t *testing.T) {
	//Arrange
	request := NewTransactionRequest{
		TransactionType: "deposit",
		Amount:          -5000.00,
	}

	//Act
	appError := request.Validate()

	//Assert
	if appError.Message != "Transaction amount cannot be negative" {
		t.Error("Invalid message while testing amount")
	}

	if appError.Code != http.StatusUnprocessableEntity {
		t.Error("Invalid code while testing amount")
	}
}
