package valueobject

import (
	"fmt"
	"math"
)

// Money represents a monetary value with precision handling
type Money struct {
	amount int64 // stored in cents (2 decimal places)
}

// NewMoney creates a new Money value from a float amount
func NewMoney(amount float64) Money {
	return Money{
		amount: int64(math.Round(amount * 100)),
	}
}

// NewMoneyFromCents creates a new Money value from cents
func NewMoneyFromCents(cents int64) Money {
	return Money{amount: cents}
}

// Amount returns the amount as a float
func (m Money) Amount() float64 {
	return float64(m.amount) / 100
}

// Cents returns the amount in cents
func (m Money) Cents() int64 {
	return m.amount
}

// Add adds another Money value
func (m Money) Add(other Money) Money {
	return Money{amount: m.amount + other.amount}
}

// Subtract subtracts another Money value
func (m Money) Subtract(other Money) Money {
	return Money{amount: m.amount - other.amount}
}

// Multiply multiplies by a factor
func (m Money) Multiply(factor float64) Money {
	return Money{
		amount: int64(math.Round(float64(m.amount) * factor)),
	}
}

// IsZero checks if the amount is zero
func (m Money) IsZero() bool {
	return m.amount == 0
}

// IsPositive checks if the amount is positive
func (m Money) IsPositive() bool {
	return m.amount > 0
}

// IsNegative checks if the amount is negative
func (m Money) IsNegative() bool {
	return m.amount < 0
}

// GreaterThan checks if m is greater than other
func (m Money) GreaterThan(other Money) bool {
	return m.amount > other.amount
}

// LessThan checks if m is less than other
func (m Money) LessThan(other Money) bool {
	return m.amount < other.amount
}

// Equals checks if m equals other
func (m Money) Equals(other Money) bool {
	return m.amount == other.amount
}

// String returns the string representation
func (m Money) String() string {
	return fmt.Sprintf("%.2f", m.Amount())
}
