package models

import (
	"time"

	"github.com/google/uuid"
)

type Payout struct {
	ID              int64
	PublicID        uuid.UUID
	UserID          int64
	TransactionID   int64
	Amount          int64
	IdempotencyKey  string
	ProviderRef     *string
	Status          string
	WalletID        *int64
	BeneficiaryID   *int64
	DestinationName *string
	BankCode        *string
	BankAccount     *string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
