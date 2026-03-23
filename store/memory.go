package store

import (
	"errors"
	"sync"
)

// MemoryStore manages cards and transactions in memory.
type MemoryStore struct {
	cards        map[string]*Card
	transactions map[string][]Transaction
	mu           sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		cards:        make(map[string]*Card),
		transactions: make(map[string][]Transaction),
	}
}

// AddCard inserts a new card into the store.
func (s *MemoryStore) AddCard(card *Card) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.cards[card.CardNumber]; exists {
		return errors.New("card already exists")
	}
	s.cards[card.CardNumber] = card
	return nil
}

// GetCard retrieves a card by its number.
func (s *MemoryStore) GetCard(cardNumber string) (*Card, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	card, exists := s.cards[cardNumber]
	if !exists {
		return nil, errors.New("card not found")
	}
	return card, nil
}

// UpdateBalance updates a card's balance safely.
func (s *MemoryStore) UpdateBalance(cardNumber string, amount int64, isTopup bool) (*Card, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	card, exists := s.cards[cardNumber]
	if !exists {
		return nil, errors.New("card not found")
	}

	if card.Status != StatusActive {
		return nil, errors.New("card is not active")
	}

	if isTopup {
		card.Balance += amount
	} else {
		if card.Balance < amount {
			return nil, errors.New("insufficient balance")
		}
		card.Balance -= amount
	}

	return card, nil
}

// LogTransaction records a transaction for a card.
func (s *MemoryStore) LogTransaction(tx Transaction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.transactions[tx.CardNumber] = append(s.transactions[tx.CardNumber], tx)
}

// GetTransactions returns all transactions for a specific card.
func (s *MemoryStore) GetTransactions(cardNumber string) []Transaction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	if txs, exists := s.transactions[cardNumber]; exists {
		// return a copy to prevent accidental modifications outside lock
		txsCopy := make([]Transaction, len(txs))
		copy(txsCopy, txs)
		return txsCopy
	}
	return []Transaction{}
}
