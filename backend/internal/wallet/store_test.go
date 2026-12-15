package wallet

import (
	"errors"
	"fmt"
	"sync"
	"testing"
)

func mustCreateAccount(t *testing.T, s *Store, owner string, balance int64) Account {
	t.Helper()
	acc, err := s.CreateAccount(owner, balance)
	if err != nil {
		t.Fatalf("CreateAccount(%q, %d): %v", owner, balance, err)
	}
	return acc
}

func mustBalance(t *testing.T, s *Store, id string) int64 {
	t.Helper()
	acc, err := s.GetAccount(id)
	if err != nil {
		t.Fatalf("GetAccount(%q): %v", id, err)
	}
	return acc.Balance
}

func TestCreateAccount(t *testing.T) {
	s := NewStore()
	got := mustCreateAccount(t, s, "Ana", 10000)
	want := Account{ID: "acc_1", Owner: "Ana", Balance: 10000}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCreateAccountValidation(t *testing.T) {
	tests := []struct {
		name    string
		owner   string
		balance int64
		wantErr error
	}{
		{"empty owner", "", 100, ErrEmptyOwner},
		{"blank owner", "   ", 100, ErrEmptyOwner},
		{"negative balance", "Ana", -1, ErrNegativeBalance},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewStore().CreateAccount(tt.owner, tt.balance)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestTransferSuccess(t *testing.T) {
	s := NewStore()
	from := mustCreateAccount(t, s, "Ana", 10000)
	to := mustCreateAccount(t, s, "Luis", 0)

	trf, err := s.Transfer(from.ID, to.ID, 2500)
	if err != nil {
		t.Fatalf("Transfer: %v", err)
	}
	if trf.ID != "trf_1" || trf.FromAccountID != from.ID || trf.ToAccountID != to.ID || trf.Amount != 2500 {
		t.Fatalf("unexpected transfer: %+v", trf)
	}
	if trf.CreatedAt.IsZero() {
		t.Fatal("created_at must be set")
	}
	if got := mustBalance(t, s, from.ID); got != 7500 {
		t.Fatalf("from balance = %d, want 7500", got)
	}
	if got := mustBalance(t, s, to.ID); got != 2500 {
		t.Fatalf("to balance = %d, want 2500", got)
	}
}

func TestTransferInsufficientFunds(t *testing.T) {
	s := NewStore()
	from := mustCreateAccount(t, s, "Ana", 1000)
	to := mustCreateAccount(t, s, "Luis", 500)

	_, err := s.Transfer(from.ID, to.ID, 1001)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("got error %v, want %v", err, ErrInsufficientFunds)
	}
	if got := mustBalance(t, s, from.ID); got != 1000 {
		t.Fatalf("from balance changed to %d", got)
	}
	if got := mustBalance(t, s, to.ID); got != 500 {
		t.Fatalf("to balance changed to %d", got)
	}
}

func TestTransferValidation(t *testing.T) {
	s := NewStore()
	a := mustCreateAccount(t, s, "Ana", 1000)
	b := mustCreateAccount(t, s, "Luis", 1000)

	tests := []struct {
		name     string
		from, to string
		amount   int64
		wantErr  error
	}{
		{"zero amount", a.ID, b.ID, 0, ErrInvalidAmount},
		{"negative amount", a.ID, b.ID, -5, ErrInvalidAmount},
		{"same account", a.ID, a.ID, 10, ErrSameAccount},
		{"empty account id", "", b.ID, 10, ErrAccountIDRequired},
		{"unknown source", "acc_99", b.ID, 10, ErrAccountNotFound},
		{"unknown destination", a.ID, "acc_99", 10, ErrAccountNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := s.Transfer(tt.from, tt.to, tt.amount)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
		})
	}

	if mustBalance(t, s, a.ID) != 1000 || mustBalance(t, s, b.ID) != 1000 {
		t.Fatal("failed transfers must not change balances")
	}
}

func TestConcurrentTransfersPreserveTotal(t *testing.T) {
	const (
		numAccounts    = 5
		initialBalance = 10000
		numTransfers   = 2000
	)

	s := NewStore()
	ids := make([]string, numAccounts)
	for i := range ids {
		ids[i] = mustCreateAccount(t, s, fmt.Sprintf("owner-%d", i), initialBalance).ID
	}

	var wg sync.WaitGroup
	for i := 0; i < numTransfers; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			from, to := ids[i%numAccounts], ids[(i+1)%numAccounts]
			if i%2 == 0 {
				from, to = to, from
			}
			_, _ = s.Transfer(from, to, int64(1+i%3000))
			_, _ = s.GetAccount(from)
		}(i)
	}
	wg.Wait()

	var total int64
	for _, id := range ids {
		balance := mustBalance(t, s, id)
		if balance < 0 {
			t.Fatalf("account %s has negative balance %d", id, balance)
		}
		total += balance
	}
	if want := int64(numAccounts * initialBalance); total != want {
		t.Fatalf("total balance = %d, want %d", total, want)
	}
}
