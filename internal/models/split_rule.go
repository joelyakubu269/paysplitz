package models

import "time"

type SplitRule struct {
	ID             int64
	UserID         int64
	AllocationType string
	Value          int64
	Priority       int64
	IsActive       bool
	WalletID       *int64
	BeneficiaryID  *int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
