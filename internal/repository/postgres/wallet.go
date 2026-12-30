package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/joelyakubu269/paysplitz/internal/db"
	"github.com/joelyakubu269/paysplitz/internal/models"
	"github.com/joelyakubu269/paysplitz/internal/repository"
)

type WalletRepository struct {
	queries *db.Queries
}

var _ repository.WalletRepository = (*WalletRepository)(nil)

func NewWalletRepository(queries *db.Queries) *WalletRepository {
	return &WalletRepository{
		queries: queries,
	}
}

func (r *WalletRepository) Create(ctx context.Context, wallet *models.Wallet) error {
	result, err := r.queries.CreateWallet(ctx, db.CreateWalletParams{
		UserID: wallet.UserID,
		Type:   wallet.Type,
	})
	if err != nil {
		return err
	}

	*wallet = *mapWallet(result)
	return nil
}

func (r *WalletRepository) GetByID(ctx context.Context, id int64) (*models.Wallet, error) {
	result, err := r.queries.GetWalletByID(ctx, id)
	if err != nil {
		return nil, err
	}

	return mapWallet(result), nil
}

func (r *WalletRepository) GetByUserID(ctx context.Context, userID int64) ([]*models.Wallet, error) {
	results, err := r.queries.GetWalletsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	wallets := make([]*models.Wallet, 0, len(results))

	for _, result := range results {
		wallets = append(wallets, mapWallet(result))
	}

	return wallets, nil
}

func (r *WalletRepository) Deactivate(ctx context.Context, id int64) error {
	return r.queries.DeactivateWallet(ctx, id)
}

func mapWallet(wallet db.Wallet) *models.Wallet {
	return &models.Wallet{
		ID:        wallet.ID,
		PublicID:  uuid.UUID(wallet.PublicID.Bytes),
		UserID:    wallet.UserID,
		Type:      wallet.Type,
		Balance:   wallet.Balance,
		IsActive:  wallet.IsActive,
		CreatedAt: wallet.CreatedAt.Time,
		UpdatedAt: wallet.UpdatedAt.Time,
	}
}
