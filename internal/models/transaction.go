package models

import "time"

type Transaction struct {
	ID          string
	ProviderRef string
	UserID      int64
	CreatedAt   time.Time
	UpdatedAt   time.Time

	AmountRecieved int64
	Status         string
}
