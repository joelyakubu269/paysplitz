package models

import (
	"time"

	"github.com/google/uuid"
)

type Beneficiary struct {
	ID          int64
	PublicID    uuid.UUID
	UserID      int64
	Name        string
	BankCode    string
	BankAccount string
	IsActive    bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
