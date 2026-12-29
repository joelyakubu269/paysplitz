package models

import "time"

type Payout struct {
	ID              int64
	UserID          int64
	AmountCredited  int64
	IndempotencyKey string
	Status          string
	CreatedAt       time.Time
	WalletID        *int64
	BeneficiaryID   *int64
}
