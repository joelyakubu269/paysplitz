package models

import (
	"time"

	"github.com/google/uuid"
)

type LedgerEntry struct {
	ID              int64
	JournalID       uuid.UUID
	LedgerAccountID int64
	TransactionID   *int64
	PayoutID        *int64
	BeneficiaryID   *int64
	EntryType       string
	Amount          int64
	CreatedAt       time.Time
}
