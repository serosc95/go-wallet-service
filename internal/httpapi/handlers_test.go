package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/serosc95/go-wallet-service/internal/wallet"
)

func newTestHandler(t *testing.T) (http.Handler, *wallet.Store) {
	t.Helper()
	store := wallet.NewStore()
	return NewHandler(store).Routes(), store
}

func doRequest(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeBody[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("invalid JSON response %q: %v", rec.Body.String(), err)
	}
	return v
}

func assertStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body: %s)", rec.Code, want, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", ct)
	}
}

func TestCreateAccount(t *testing.T) {
	h, _ := newTestHandler(t)

	rec := doRequest(t, h, http.MethodPost, "/accounts", `{"owner":"Ana","initial_balance":10000}`)

	assertStatus(t, rec, http.StatusCreated)
	got := decodeBody[wallet.Account](t, rec)
	want := wallet.Account{ID: "acc_1", Owner: "Ana", Balance: 10000}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestCreateAccountBadRequest(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"owner":`},
		{"empty body", ``},
		{"empty owner", `{"owner":"","initial_balance":100}`},
		{"negative balance", `{"owner":"Ana","initial_balance":-1}`},
		{"wrong type", `{"owner":"Ana","initial_balance":"100"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, _ := newTestHandler(t)
			rec := doRequest(t, h, http.MethodPost, "/accounts", tt.body)
			assertStatus(t, rec, http.StatusBadRequest)
			if resp := decodeBody[errorResponse](t, rec); resp.Error == "" {
				t.Fatal("error message must not be empty")
			}
		})
	}
}

func TestGetAccount(t *testing.T) {
	h, store := newTestHandler(t)
	created, _ := store.CreateAccount("Ana", 10000)

	rec := doRequest(t, h, http.MethodGet, "/accounts/"+created.ID, "")
	assertStatus(t, rec, http.StatusOK)
	if got := decodeBody[wallet.Account](t, rec); got != created {
		t.Fatalf("got %+v, want %+v", got, created)
	}

	rec = doRequest(t, h, http.MethodGet, "/accounts/acc_99", "")
	assertStatus(t, rec, http.StatusNotFound)
}

func TestCreateTransfer(t *testing.T) {
	h, store := newTestHandler(t)
	from, _ := store.CreateAccount("Ana", 10000)
	to, _ := store.CreateAccount("Luis", 0)

	body := `{"from_account_id":"` + from.ID + `","to_account_id":"` + to.ID + `","amount":2500}`
	rec := doRequest(t, h, http.MethodPost, "/transfers", body)

	assertStatus(t, rec, http.StatusCreated)
	trf := decodeBody[wallet.Transfer](t, rec)
	if trf.ID != "trf_1" || trf.FromAccountID != from.ID || trf.ToAccountID != to.ID || trf.Amount != 2500 {
		t.Fatalf("unexpected transfer: %+v", trf)
	}
	if trf.CreatedAt.IsZero() {
		t.Fatal("created_at must be set")
	}

	gotFrom, _ := store.GetAccount(from.ID)
	gotTo, _ := store.GetAccount(to.ID)
	if gotFrom.Balance != 7500 || gotTo.Balance != 2500 {
		t.Fatalf("balances = %d/%d, want 7500/2500", gotFrom.Balance, gotTo.Balance)
	}
}

func TestCreateTransferErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{"malformed JSON", `{"from_account_id":`, http.StatusBadRequest},
		{"zero amount", `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":0}`, http.StatusBadRequest},
		{"negative amount", `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":-10}`, http.StatusBadRequest},
		{"same account", `{"from_account_id":"acc_1","to_account_id":"acc_1","amount":10}`, http.StatusBadRequest},
		{"unknown source", `{"from_account_id":"acc_99","to_account_id":"acc_2","amount":10}`, http.StatusNotFound},
		{"unknown destination", `{"from_account_id":"acc_1","to_account_id":"acc_99","amount":10}`, http.StatusNotFound},
		{"insufficient funds", `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":1001}`, http.StatusUnprocessableEntity},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, store := newTestHandler(t)
			_, _ = store.CreateAccount("Ana", 1000)
			_, _ = store.CreateAccount("Luis", 0)

			rec := doRequest(t, h, http.MethodPost, "/transfers", tt.body)

			assertStatus(t, rec, tt.wantStatus)
			if resp := decodeBody[errorResponse](t, rec); resp.Error == "" {
				t.Fatal("error message must not be empty")
			}
		})
	}
}
