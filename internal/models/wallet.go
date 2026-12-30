package models

import "time"

type Wallet struct {
	ID        int64
	UserID    int64
	Type      string
	Balance   int64
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
