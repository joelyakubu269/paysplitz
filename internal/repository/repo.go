package repository

import (
	"context"

	"github.com/joelyakubu269/paysplitz/internal/models"
)

type WalletRepository interface {
	GETByID(ctx context.Context, id int64) (*models.Wallet, error)
	UPDATEByID(ctx context.Context, id int64) (*models.Wallet, error)
}
