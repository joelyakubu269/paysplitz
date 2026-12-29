package models

import "time"

type SplitRule struct {
	ID            int64
	isActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
	priority      string
	WalletID      *int64
	BeneficiaryID *int64
}
