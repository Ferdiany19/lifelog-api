package transfers

import "time"

type Transfer struct {
	ID                   int64     `json:"id"`
	UserID               int64     `json:"-"`
	SourceAccountID      int64     `json:"source_account_id"`
	DestinationAccountID int64     `json:"destination_account_id"`
	Type                 string    `json:"type"`
	Amount               string    `json:"amount"`
	TransactionDate      time.Time `json:"transaction_date"`
	Description          string    `json:"description"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type TransferInput struct {
	SourceAccountID      int64  `json:"source_account_id" validate:"required,gt=0"`
	DestinationAccountID int64  `json:"destination_account_id" validate:"required,gt=0"`
	Amount               string `json:"amount" validate:"required"`
	TransactionDate      string `json:"transaction_date" validate:"required"`
	Description          string `json:"description" validate:"max=500"`
}
