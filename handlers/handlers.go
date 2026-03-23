package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"payment-switch/store"
	"payment-switch/utils"
)

// API holds the dependencies for the handlers
type API struct {
	Store *store.MemoryStore
}

// TransactionRequest is the expected JSON input
type TransactionRequest struct {
	CardNumber string `json:"cardNumber"`
	PIN        string `json:"pin"`
	Type       string `json:"type"` // withdraw, topup
	Amount     int64  `json:"amount"`
}

// TransactionResponse is the JSON output
type TransactionResponse struct {
	Status   string `json:"status"`
	RespCode string `json:"respCode"`
	Message  string `json:"message,omitempty"`
	Balance  int64  `json:"balance,omitempty"`
}

func (api *API) HandleTransaction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendResponse(w, "FAILED", "99", "Invalid request body", 0, http.StatusBadRequest)
		return
	}

	// Validate card
	card, err := api.Store.GetCard(req.CardNumber)
	if err != nil || card.Status != store.StatusActive {
		sendResponse(w, "FAILED", "05", "Invalid card", 0, http.StatusOK)
		return
	}

	// Validate PIN
	if !utils.CheckPIN(req.PIN, card.PinHash) {
		sendResponse(w, "FAILED", "06", "Invalid PIN", 0, http.StatusOK)
		return
	}

	// Validate Transaction Type and Amount
	if req.Type != store.TxTypeWithdraw && req.Type != store.TxTypeTopup {
		sendResponse(w, "FAILED", "99", "Invalid transaction type", 0, http.StatusOK)
		return
	}
	if req.Amount <= 0 {
		sendResponse(w, "FAILED", "99", "Amount must be greater than 0", 0, http.StatusOK)
		return
	}

	// Process logic
	isTopup := req.Type == store.TxTypeTopup
	updatedCard, err := api.Store.UpdateBalance(req.CardNumber, req.Amount, isTopup)
	if err != nil {
		if err.Error() == "insufficient balance" {
			sendResponse(w, "FAILED", "99", "Insufficient balance", 0, http.StatusOK)
		} else {
			sendResponse(w, "FAILED", "99", "Internal error", 0, http.StatusOK)
		}
		// Log failed transaction
		api.Store.LogTransaction(store.Transaction{
			TransactionID: generateTxID(),
			CardNumber:    req.CardNumber,
			Type:          req.Type,
			Amount:        req.Amount,
			Status:        store.TxStatusFailed,
			Timestamp:     time.Now(),
		})
		return
	}

	// Log successful transaction
	api.Store.LogTransaction(store.Transaction{
		TransactionID: generateTxID(),
		CardNumber:    req.CardNumber,
		Type:          req.Type,
		Amount:        req.Amount,
		Status:        store.TxStatusSuccess,
		Timestamp:     time.Now(),
	})

	sendResponse(w, "SUCCESS", "00", "", updatedCard.Balance, http.StatusOK)
}

func (api *API) HandleGetBalance(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/card/balance/"), "/")
	if len(pathParts) != 1 || pathParts[0] == "" {
		http.Error(w, "Missing card number", http.StatusBadRequest)
		return
	}
	cardNumber := pathParts[0]

	card, err := api.Store.GetCard(cardNumber)
	if err != nil {
		http.Error(w, "Card not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"cardNumber": card.CardNumber,
		"balance":    card.Balance,
		"status":     card.Status,
	})
}

func (api *API) HandleGetTransactions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/card/transactions/"), "/")
	if len(pathParts) != 1 || pathParts[0] == "" {
		http.Error(w, "Missing card number", http.StatusBadRequest)
		return
	}
	cardNumber := pathParts[0]

	txs := api.Store.GetTransactions(cardNumber)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(txs)
}

func sendResponse(w http.ResponseWriter, status, respCode, message string, balance int64, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	resp := TransactionResponse{
		Status:   status,
		RespCode: respCode,
	}
	if message != "" {
		resp.Message = message
	}
	if status == "SUCCESS" {
		resp.Balance = balance
	}

	json.NewEncoder(w).Encode(resp)
}

func generateTxID() string {
	return fmt.Sprintf("tx-%d", time.Now().UnixNano())
}
