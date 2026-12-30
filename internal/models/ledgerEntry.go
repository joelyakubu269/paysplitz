package models

import "time"

type LedgerEntry struct {
	ID              int64
	JournalID       int64
	LedgerAccountID int64
	EntryType       string
	Amount          int64
	CreatedAt       time.Time
}
