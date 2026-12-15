package main

import (
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/serosc95/go-wallet-service/internal/httpapi"
	"github.com/serosc95/go-wallet-service/internal/wallet"
)

func main() {
	store := wallet.NewStore()
	handler := httpapi.NewHandler(store)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Printf("wallet service listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}
