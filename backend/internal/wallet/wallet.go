package wallet

import (
	"errors"
	"time"
)

type Account struct {
	ID      string `json:"id"`
	Owner   string `json:"owner"`
	Balance int64  `json:"balance"`
}

type Transfer struct {
	ID            string    `json:"id"`
	FromAccountID string    `json:"from_account_id"`
	ToAccountID   string    `json:"to_account_id"`
	Amount        int64     `json:"amount"`
	CreatedAt     time.Time `json:"created_at"`
}

var (
	ErrEmptyOwner        = errors.New("owner is required")
	ErrNegativeBalance   = errors.New("initial_balance must be greater than or equal to 0")
	ErrAccountIDRequired = errors.New("from_account_id and to_account_id are required")
	ErrInvalidAmount     = errors.New("amount must be greater than 0")
	ErrSameAccount       = errors.New("cannot transfer to the same account")
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)
