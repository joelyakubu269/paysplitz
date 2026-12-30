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
	GETByID(ctx context.Context, id int64) (*models.Beneficiary, error)
	UPDATEByID(ctx context.Context, id int64) (*models.Beneficiary, error)
	READByID(ctx context.Context, id int64) (*models.Beneficiary, error)
	DELETEByID(ctx context.Context, id int64) (*models.SplitRule, error) // deactivate by making it false

}
type TransactionRepository interface {
	GETByID(ctx context.Context, id int64) (*models.Transaction, error)
	UPDATEByID(ctx context.Context, id int64) (*models.Transaction, error)
	READByID(ctx context.Context, id int64) (*models.Transaction, error)
	DELETEByID(ctx context.Context, id int64) (*models.Transaction, error) // deactivate by making it false

}
type PayoutRepository interface {
	GETByID(ctx context.Context, id int64) (*models.Payout, error)
	UPDATEByID(ctx context.Context, id int64) (*models.Payout, error)
	READByID(ctx context.Context, id int64) (*models.Payout, error)
	DELETEByID(ctx context.Context, id int64) (*models.SplitRule, error) // deactivate by making it false

}
