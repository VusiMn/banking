package domain

import "time"

type Transaction struct {
	CustomerId      string
	Amount          float64
	TransactionId   string
	AccountId       string
	NewBalance      float64
	TransactionType string
	TransactionDate time.Time
}
