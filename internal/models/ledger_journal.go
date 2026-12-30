package models

import "time"

type LedgerJournal struct {
	ID            int64
	TransactionID *int64
	PayoutID      *int64
	EventType     string
	CreatedAt     time.Time
}
