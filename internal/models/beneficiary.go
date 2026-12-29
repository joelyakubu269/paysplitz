package models

import "time"

type Beneficiary struct {
	ID          int64
	UserID      int64
	Name        string
	BankCode    string
	BankAccount string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
