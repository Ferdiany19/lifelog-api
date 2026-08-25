package categories

import "time"

type Category struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"-"`
	ParentID  *int64    `json:"parent_id"`
	Name      string    `json:"name"`
	Type      string    `json:"type"`
	Icon      string    `json:"icon"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CategoryInput struct {
	ParentID *int64 `json:"parent_id"`
	Name     string `json:"name" validate:"required,max=100"`
	Type     string `json:"type" validate:"required,max=7"`
	Icon     string `json:"icon" validate:"max=100"`
	IsActive *bool  `json:"is_active"`
}
