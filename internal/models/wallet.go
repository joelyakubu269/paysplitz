package models

import (
	"time"

	"github.com/google/uuid"
)

type Wallet struct {
	ID        int64
	PublicID  uuid.UUID
	UserID    int64
	Type      string
	Balance   int64
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
