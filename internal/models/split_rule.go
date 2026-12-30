package models

import (
	"time"

	"github.com/google/uuid"
)

type SplitRule struct {
	ID             int64
	PublicID       uuid.UUID
	UserID         int64
	AllocationType string
	Value          int64
	Priority       int32
	IsActive       bool
	WalletID       *int64
	BeneficiaryID  *int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
