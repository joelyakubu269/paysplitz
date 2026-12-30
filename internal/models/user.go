package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID        int64
	PublicID  uuid.UUID
	Name      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}
