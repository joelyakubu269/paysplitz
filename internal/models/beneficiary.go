package models

import "time"

type Beneficiary struct {
	ID          int64
	UserID      int64
	BankAccount string
	BankName    string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}
