package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID             int64
	PublicID       uuid.UUID
	UserID         int64
	ProviderRef    string
	AmountReceived int64
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
