package models

import "time"

type LedgerEntry struct {
	ID            int64
	TransactionID int64
	WalletID      int64
	EntryType     string
	Amount        int64
	CreatedAt     time.Time
}
