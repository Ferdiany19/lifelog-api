package transactions

import "time"

type Transaction struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"-"`
	AccountID       int64     `json:"account_id"`
	CategoryID      int64     `json:"category_id"`
	Type            string    `json:"type"`
	Amount          string    `json:"amount"`
	TransactionDate time.Time `json:"transaction_date"`
	Description     string    `json:"description"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type TransactionInput struct {
	AccountID       int64  `json:"account_id" validate:"required,gt=0"`
	CategoryID      int64  `json:"category_id" validate:"required,gt=0"`
	Type            string `json:"type" validate:"required,max=8"`
	Amount          string `json:"amount" validate:"required"`
	TransactionDate string `json:"transaction_date" validate:"required"`
	Description     string `json:"description" validate:"max=500"`
}

type Filters struct {
	Page       int
	Limit      int
	DateFrom   *time.Time
	DateTo     *time.Time
	AccountID  *int64
	CategoryID *int64
	Type       string
}

type ListResult struct {
	Items []Transaction
	Total int64
}
