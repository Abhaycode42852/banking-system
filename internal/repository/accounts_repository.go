package repository

import (
	"context"

	customerrors "banking-system/internal/errors"
	"banking-system/internal/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository struct {
	db *pgxpool.Pool
}

func NewAccountRepository(db *pgxpool.Pool) *AccountRepository {
	return &AccountRepository{
		db: db,
	}
}

func (r *AccountRepository) CreateAccount(
	ctx context.Context,
	account *models.Account,
) error {

	query := `
		INSERT INTO accounts (
			account_id,
			name,
			email,
			balance,
			status,
			created_at,
			updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7)
	`

	_, err := r.db.Exec(
		ctx,
		query,
		account.AccountID,
		account.Name,
		account.Email,
		account.Balance,
		account.Status,
		account.CreatedAt,
		account.UpdatedAt,
	)

	if err != nil {
		return err
	}

	return nil
}

func (r *AccountRepository) GetAccountByID(
	ctx context.Context,
	accountID uuid.UUID,
) (*models.Account, error) {

	query := `
		SELECT
			account_id,
			name,
			email,
			balance,
			status,
			created_at,
			updated_at
		FROM accounts
		WHERE account_id = $1
	`

	account := &models.Account{}

	err := r.db.QueryRow(
		ctx,
		query,
		accountID,
	).Scan(
		&account.AccountID,
		&account.Name,
		&account.Email,
		&account.Balance,
		&account.Status,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err != nil {

		if err == pgx.ErrNoRows {
			return nil, customerrors.ErrAccountNotFound
		}

		return nil, err
	}

	return account, nil
}
