package repository

import (
	"emx/model"
	"sync"
)

type WalletRepository interface {
	SaveTrx(tx model.Tansection) error
	GetBalance(userID string) int64
	GetHistory(userID string) []model.Tansection
}

type InMemoryWalletRepository struct {
	mu       sync.Mutex
	history  map[string][]model.Tansection // userID -> transactions
	balance  map[string]int64               // userID -> balance
	nextID   int64
}

func NewInMemoryWalletRepository() *InMemoryWalletRepository {
	return &InMemoryWalletRepository{
		history: make(map[string][]model.Tansection),
		balance: make(map[string]int64),
		nextID:  1,
	}
}

func (r *InMemoryWalletRepository) SaveTrx(tx model.Tansection) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Generate transaction ID
	tx.ID = r.nextID
	r.nextID++

	// Update balance per user
	if tx.Type == model.Deposit {
		r.balance[tx.UserID] += tx.Amount
	} else if tx.Type == model.Payment {
		r.balance[tx.UserID] -= tx.Amount
	}

	// Save transaction per user
	r.history[tx.UserID] = append(r.history[tx.UserID], tx)

	return nil
}

func (r *InMemoryWalletRepository) GetBalance(userID string) int64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.balance[userID]
}

func (r *InMemoryWalletRepository) GetHistory(userID string) []model.Tansection {
	r.mu.Lock()
	defer r.mu.Unlock()

	result := make([]model.Tansection, len(r.history[userID]))
	copy(result, r.history[userID])
	return result
}
