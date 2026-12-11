package wallet

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

type Store struct {
	mu        sync.RWMutex
	accounts  map[string]*Account
	transfers []Transfer
	accSeq    int
	trfSeq    int
}

func NewStore() *Store {
	return &Store{accounts: make(map[string]*Account)}
}

func (s *Store) CreateAccount(owner string, initialBalance int64) (Account, error) {
	if strings.TrimSpace(owner) == "" {
		return Account{}, ErrEmptyOwner
	}
	if initialBalance < 0 {
		return Account{}, ErrNegativeBalance
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	s.accSeq++
	acc := &Account{
		ID:      fmt.Sprintf("acc_%d", s.accSeq),
		Owner:   owner,
		Balance: initialBalance,
	}
	s.accounts[acc.ID] = acc
	return *acc, nil
}

func (s *Store) GetAccount(id string) (Account, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	acc, ok := s.accounts[id]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	return *acc, nil
}

func (s *Store) Transfer(fromID, toID string, amount int64) (Transfer, error) {
	if fromID == "" || toID == "" {
		return Transfer{}, ErrAccountIDRequired
	}
	if amount <= 0 {
		return Transfer{}, ErrInvalidAmount
	}
	if fromID == toID {
		return Transfer{}, ErrSameAccount
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	from, ok := s.accounts[fromID]
	if !ok {
		return Transfer{}, ErrAccountNotFound
	}
	to, ok := s.accounts[toID]
	if !ok {
		return Transfer{}, ErrAccountNotFound
	}
	if from.Balance < amount {
		return Transfer{}, ErrInsufficientFunds
	}

	from.Balance -= amount
	to.Balance += amount

	s.trfSeq++
	t := Transfer{
		ID:            fmt.Sprintf("trf_%d", s.trfSeq),
		FromAccountID: fromID,
		ToAccountID:   toID,
		Amount:        amount,
		CreatedAt:     time.Now().UTC().Truncate(time.Second),
	}
	s.transfers = append(s.transfers, t)
	return t, nil
}
