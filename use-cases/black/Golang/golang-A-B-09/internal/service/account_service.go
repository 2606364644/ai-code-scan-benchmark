package service

import (
	"fmt"

	"finquery09/internal/model"
	"finquery09/internal/repository"
)

type AccountService struct {
	accountRepo *repository.AccountRepository
}

func NewAccountService(accountRepo *repository.AccountRepository) *AccountService {
	return &AccountService{accountRepo: accountRepo}
}

func (s *AccountService) Create(req *model.CreateAccountRequest) (*model.Account, error) {
	if req.AccountNo == "" {
		return nil, fmt.Errorf("account_no is required")
	}
	return s.accountRepo.Create(req)
}

func (s *AccountService) GetByID(id int64) (*model.Account, error) {
	return s.accountRepo.GetByID(id)
}

func (s *AccountService) ListByOwner(ownerID int64) ([]model.Account, error) {
	return s.accountRepo.ListByOwner(ownerID)
}

func (s *AccountService) GetActiveAccounts() ([]model.Account, error) {
	return s.accountRepo.GetActiveAccounts()
}

func (s *AccountService) GetStats(id int64) (*model.AccountStats, error) {
	_, err := s.accountRepo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("account not found: %w", err)
	}
	return s.accountRepo.GetStats(id)
}

func (s *AccountService) UpdateBalance(id int64, delta float64) error {
	if delta == 0 {
		return fmt.Errorf("delta cannot be zero")
	}
	return s.accountRepo.UpdateBalance(id, delta)
}
