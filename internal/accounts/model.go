package accounts

import "time"

type Account struct {
	ID             int64     `json:"id"`
	UserID         int64     `json:"-"`
	Name           string    `json:"name"`
	Type           string    `json:"type"`
	Currency       string    `json:"currency"`
	InitialBalance string    `json:"initial_balance"`
	IsActive       bool      `json:"is_active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type AccountInput struct {
	Name           string `json:"name" validate:"required,max=100"`
	Type           string `json:"type" validate:"required,max=20"`
	Currency       string `json:"currency" validate:"omitempty,max=3"`
	InitialBalance string `json:"initial_balance"`
	IsActive       *bool  `json:"is_active"`
}
