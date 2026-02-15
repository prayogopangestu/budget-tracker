package valueobject

import (
	"errors"
)

// TransactionType represents the type of transaction
type TransactionType string

const (
	TransactionTypeIncome  TransactionType = "income"
	TransactionTypeExpense TransactionType = "expense"
)

var (
	ErrInvalidTransactionType = errors.New("invalid transaction type")
)

// NewTransactionType creates a new TransactionType
func NewTransactionType(t string) (TransactionType, error) {
	switch TransactionType(t) {
	case TransactionTypeIncome, TransactionTypeExpense:
		return TransactionType(t), nil
	default:
		return "", ErrInvalidTransactionType
	}
}

// String returns the string representation
func (t TransactionType) String() string {
	return string(t)
}

// IsValid checks if the transaction type is valid
func (t TransactionType) IsValid() bool {
	return t == TransactionTypeIncome || t == TransactionTypeExpense
}

// IsIncome checks if the transaction is income
func (t TransactionType) IsIncome() bool {
	return t == TransactionTypeIncome
}

// IsExpense checks if the transaction is expense
func (t TransactionType) IsExpense() bool {
	return t == TransactionTypeExpense
}
