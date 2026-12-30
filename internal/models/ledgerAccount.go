package models

import "time"

type LedgerAccount struct {
	ID        int64
	UserID    *int64
	WalletID  *int64
	Name      string
	AccountType string
	Currency  string
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
