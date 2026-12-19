package dto

import "testing"

func TestNewTransactionRequestValidate(t *testing.T) {
	tests := []struct {
		name    string
		request NewTransactionRequest
		wantErr bool
	}{
		{name: "deposit", request: NewTransactionRequest{TransactionType: "deposit", Amount: 25}},
		{name: "withdrawal", request: NewTransactionRequest{TransactionType: "withdrawal", Amount: 25}},
		{name: "case and surrounding whitespace", request: NewTransactionRequest{TransactionType: " DEPOSIT ", Amount: 0}},
		{name: "invalid type", request: NewTransactionRequest{TransactionType: "transfer", Amount: 25}, wantErr: true},
		{name: "negative amount", request: NewTransactionRequest{TransactionType: "deposit", Amount: -1}, wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			// Act
			err := test.request.Validate()

			// Assert
			if (err != nil) != test.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, test.wantErr)
			}
		})
	}
}
