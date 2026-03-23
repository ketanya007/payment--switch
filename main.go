package main

import (
	"log"
	"net/http"

	"payment-switch/handlers"
	"payment-switch/store"
	"payment-switch/utils"
)

func main() {
	// Initialize memory store
	memoryStore := store.NewMemoryStore()

	// Preload a test card
	testCard := &store.Card{
		CardNumber: "4123456789012345",
		CardHolder: "John Doe",
		PinHash:    utils.HashPIN("1234"),
		Balance:    1000,
		Status:     store.StatusActive,
	}
	
	if err := memoryStore.AddCard(testCard); err != nil {
		log.Fatalf("Failed to preload card: %v", err)
	}

	// Setup API
	api := &handlers.API{
		Store: memoryStore,
	}

	// Setup multiplexer
	mux := http.NewServeMux()
	mux.HandleFunc("/api/transaction", api.HandleTransaction)
	mux.HandleFunc("/api/card/balance/", api.HandleGetBalance)
	mux.HandleFunc("/api/card/transactions/", api.HandleGetTransactions)

	// Start server
	port := ":8080"
	log.Printf("Server running on port %s", port)
	log.Printf("Preloaded test card: %s (PIN: 1234)", testCard.CardNumber)
	
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
