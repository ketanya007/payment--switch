package store

import "time"

const (
	StatusActive  = "ACTIVE"
	StatusBlocked = "BLOCKED"

	TxTypeWithdraw = "withdraw"
	TxTypeTopup    = "topup"

	TxStatusSuccess = "SUCCESS"
	TxStatusFailed  = "FAILED"
)

type Card struct {
	CardNumber   string `json:"cardNumber"`
	CardHolder   string `json:"cardHolder"`
	PinHash      string `json:"pinHash"` // SHA256 hashed PIN
	Balance      int64  `json:"balance"` // Using int64 to avoid floating point issues
	Status       string `json:"status"`
}

type Transaction struct {
	TransactionID string    `json:"transactionId"`
	CardNumber    string    `json:"cardNumber"`
	Type          string    `json:"type"`   // withdraw / topup
	Amount        int64     `json:"amount"`
	Status        string    `json:"status"` // SUCCESS / FAILED
	Timestamp     time.Time `json:"timestamp"`
}
