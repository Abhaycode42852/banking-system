package service

import (
	"context"
	"time"

	"banking-system/internal/models"
	"banking-system/internal/repository"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountService struct {
	accountRepo *repository.AccountRepository
}

func NewAccountService(
	accountRepo *repository.AccountRepository,
) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
	}
}

func (s *AccountService) CreateAccount(
	ctx context.Context,
	name string,
	email string,
) (*models.Account, error) {

	account := &models.Account{
		AccountID: uuid.New(),
		Name:      name,
		Email:     email,
		Balance:   decimal.Zero,
		Status:    "ACTIVE",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.accountRepo.CreateAccount(
		ctx,
		account,
	)
	if err != nil {
		return nil, err
	}

	return account, nil
}

func (s *AccountService) GetAccountByID(
	ctx context.Context,
	accountID uuid.UUID,
) (*models.Account, error) {

	return s.accountRepo.GetAccountByID(
		ctx,
		accountID,
	)
}
