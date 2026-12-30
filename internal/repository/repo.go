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
	GetByID(ctx context.Context, id int64) (*models.Transaction, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Transaction, error)
}

type PayoutRepository interface {
	Create(ctx context.Context, payout *models.Payout) error
	GetByID(ctx context.Context, id int64) (*models.Payout, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.Payout, error)
	UpdateStatus(ctx context.Context, id int64, status string) error
}

type LedgerAccountRepository interface {
	Create(ctx context.Context, account *models.LedgerAccount) error
	GetByID(ctx context.Context, id int64) (*models.LedgerAccount, error)
	GetByUserID(ctx context.Context, userID int64) ([]*models.LedgerAccount, error)
}

type LedgerJournalRepository interface {
	Create(ctx context.Context, journal *models.LedgerJournal) error
	GetByID(ctx context.Context, id int64) (*models.LedgerJournal, error)
}

type LedgerEntryRepository interface {
	Create(ctx context.Context, entry *models.LedgerEntry) error
	GetByJournalID(ctx context.Context, journalID int64) ([]*models.LedgerEntry, error)
	GetByAccountID(ctx context.Context, accountID int64) ([]*models.LedgerEntry, error)
}
