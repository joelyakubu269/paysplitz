package models

import "time"

type Transaction struct {
	UserID         int64
	CreatedAt      time.Time
	AmountRecieved int64
	Status         string
}
