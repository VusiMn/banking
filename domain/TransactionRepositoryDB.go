package domain

import (
	"database/sql"
	"errors"
	"strconv"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/vusimn/banking/errs"
	"github.com/vusimn/banking/logger"
)

type TransactionRepositoryDb struct {
	client *sqlx.DB
}

func (d TransactionRepositoryDb) CreateTransaction(customerId, accountId, transactionType string, amount float64) (*Transaction, *errs.AppError) {
	if amount < 0 {
		return nil, errs.NewValidationError("Transaction amount cannot be negative")
	}
	if transactionType != "withdrawal" && transactionType != "deposit" {
		return nil, errs.NewValidationError("Transaction type should be withdrawal or deposit")
	}

	tx, err := d.client.Beginx()
	if err != nil {
		logger.Error("Error while starting transaction: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}
	defer func() {
		_ = tx.Rollback()
	}()

	var balance float64
	err = tx.Get(&balance, "SELECT amount FROM accounts WHERE account_id = ? AND customer_id = ? FOR UPDATE", accountId, customerId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.NewNotFoundError("account not found")
		}
		logger.Error("Error while finding account for transaction: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}

	if transactionType == "withdrawal" {
		if amount > balance {
			return nil, errs.NewValidationError("Insufficient funds")
		}
		balance -= amount
	} else {
		balance += amount
	}

	_, err = tx.Exec("UPDATE accounts SET amount = ? WHERE account_id = ? AND customer_id = ?", balance, accountId, customerId)
	if err != nil {
		logger.Error("Error while updating account balance: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}

	result, err := tx.Exec("INSERT INTO transactions (account_id, amount, transaction_type, transaction_date) VALUES (?, ?, ?, ?)", accountId, amount, transactionType, time.Now())
	if err != nil {
		logger.Error("Error while recording transaction: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}

	id, err := result.LastInsertId()
	if err != nil {
		logger.Error("Error while getting transaction ID: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}

	if err := tx.Commit(); err != nil {
		logger.Error("Error while committing transaction: " + err.Error())
		return nil, errs.NewUnexpectedError("Unexpected error from database")
	}

	return &Transaction{
		TransactionId: strconv.FormatInt(id, 10),
		Balance:       balance,
	}, nil
}

func NewTransactionRepositoryDb(dbClient *sqlx.DB) TransactionRepositoryDb {
	return TransactionRepositoryDb{client: dbClient}
}
