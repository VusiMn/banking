package domain

import "testing"

func TestCanWithdrawal(t *testing.T) {
	tests := []struct {
		name   string
		amount float64
		want   bool
	}{
		{name: "within balance", amount: 50, want: true},
		{name: "exact balance", amount: 100, want: true},
		{name: "exceeds balance", amount: 101, want: false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Arrange
			account := Account{Amount: 100}

			// Act
			got := account.canWithdrawal(test.amount)

			// Assert
			if got != test.want {
				t.Errorf("canWithdrawal(%v) = %t, want %t", test.amount, got, test.want)
			}
		})
	}
}
