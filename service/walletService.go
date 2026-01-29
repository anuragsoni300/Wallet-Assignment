package service

import (
	"emx/model"
	"emx/repository"
	"errors"
	"time"
)

type WalletService struct {
	repo repository.WalletRepository
}

func NewWalletService(repo repository.WalletRepository) *WalletService {
	return &WalletService{repo: repo}
}

// Deposit money for a user
func (s *WalletService) Deposit(userID string, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	tx := model.Tansection{
		UserID:     userID,
		Type:       model.Deposit,
		Amount:     amount,
		TimeStanmp: time.Now(),
	}

	return s.repo.SaveTrx(tx)
}

// Pay money for a user
func (s *WalletService) Pay(userID string, amount int64) error {
	if amount <= 0 {
		return errors.New("amount must be greater than 0")
	}

	currentBalance := s.repo.GetBalance(userID)
	if currentBalance < amount {
		return errors.New("insufficient balance")
	}

	tx := model.Tansection{
		UserID:     userID,
		Type:       model.Payment,
		Amount:     amount,
		TimeStanmp: time.Now(),
	}

	return s.repo.SaveTrx(tx)
}

// Get current wallet balance for a user
func (s *WalletService) GetBalance(userID string) int64 {
	return s.repo.GetBalance(userID)
}

// Get transaction history for a user
func (s *WalletService) GetHistory(userID string) []model.Tansection {
	return s.repo.GetHistory(userID)
}
