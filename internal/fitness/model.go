package fitness

import "time"

type Measurement struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"-"`
	MeasurementDate time.Time `json:"measurement_date"`
	Weight          *string   `json:"weight,omitempty"`
	BodyFat         *string   `json:"body_fat,omitempty"`
	Waist           *string   `json:"waist,omitempty"`
	Chest           *string   `json:"chest,omitempty"`
	Arm             *string   `json:"arm,omitempty"`
	Hip             *string   `json:"hip,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type MeasurementInput struct {
	MeasurementDate string  `json:"measurement_date" validate:"required"`
	Weight          *string `json:"weight"`
	BodyFat         *string `json:"body_fat"`
	Waist           *string `json:"waist"`
	Chest           *string `json:"chest"`
	Arm             *string `json:"arm"`
	Hip             *string `json:"hip"`
}

type WeightTrend struct {
	CurrentWeight  *string `json:"current_weight,omitempty"`
	StartingWeight *string `json:"starting_weight,omitempty"`
	Difference     *string `json:"difference,omitempty"`
	RecentTrend    string  `json:"recent_trend"`
}

type ListResult struct {
	Items       []Measurement `json:"items"`
	WeightTrend WeightTrend   `json:"weight_trend"`
}
