package models

import "time"

type Payout struct {
	ID             int64
	Amount         int64
	IdempotencyKey string
	ProviderRef    string
	Status         string
	WalletID       *int64
	BeneficiaryID  *int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
