package budgets

import "time"

type Budget struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"-"`
	CategoryID int64      `json:"category_id"`
	PeriodType string     `json:"period_type"`
	StartsOn   time.Time  `json:"starts_on"`
	EndsOn     *time.Time `json:"ends_on"`
	Amount     string     `json:"amount"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type BudgetInput struct {
	CategoryID int64  `json:"category_id" validate:"required,gt=0"`
	PeriodType string `json:"period_type" validate:"required,oneof=DAILY WEEKLY MONTHLY"`
	Amount     string `json:"amount" validate:"required"`
	StartsOn   string `json:"starts_on" validate:"required"`
	EndsOn     string `json:"ends_on"`
}

type BudgetUpdateInput struct {
	Amount        string `json:"amount" validate:"required"`
	EffectiveFrom string `json:"effective_from" validate:"required"`
}

type EndInput struct { EndsOn string `json:"ends_on" validate:"required"` }

type SummaryItem struct {
	BudgetID       int64  `json:"budget_id"`
	CategoryID     int64  `json:"category_id"`
	CategoryName   string `json:"category_name"`
	PeriodType     string `json:"period_type"`
	PeriodStart    string `json:"period_start"`
	PeriodEnd      string `json:"period_end"`
	BudgetAmount   string `json:"budget_amount"`
	CarryOver      string `json:"carry_over"`
	Spent          string `json:"spent"`
	Available      string `json:"available"`
	Remaining      string `json:"remaining"`
	PercentageUsed string `json:"percentage_used"`
}
