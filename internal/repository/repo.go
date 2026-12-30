package repository

import (
	"context"

	"github.com/joelyakubu269/paysplitz/internal/models"
)

type WalletRepository interface {
	Create(ctx context.Context, wallet *models.Wallet) error
	GetByID(ctx context.Context, id int64) (*models.Wallet, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Wallet, error)
	Deactivate(ctx context.Context, id int64) error
}
type BeneficiaryRepository interface {
	Create(ctx context.Context, beneficiary *models.Beneficiary) error
	GetByID(ctx context.Context, id int64) (*models.Beneficiary, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Beneficiary, error)
	Update(ctx context.Context, beneficiary *models.Beneficiary) error
	Deactivate(ctx context.Context, id int64) error
}
type TransactionRepository interface {
	Create(ctx context.Context, transaction *models.Transaction) error
	GetByID(ctx context.Context, id int64) (models.Transaction, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Transaction, error)
}
type PayoutRepository interface {
	GETByID(ctx context.Context, id int64) (*models.Payout, error)
	UPDATEByID(ctx context.Context, id int64) (*models.Payout, error)
	READByID(ctx context.Context, id int64) (*models.Payout, error)
	DELETEByID(ctx context.Context, id int64) (*models.SplitRule, error) // deactivate by making it false

}
