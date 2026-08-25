package workouts

import "time"

const (
	TypeRunning = "RUNNING"
	TypeWalking = "WALKING"
	TypeGym     = "GYM"
	TypeCycling = "CYCLING"
	TypeOther   = "OTHER"
)

type Workout struct {
	ID                      int64        `json:"id"`
	UserID                  int64        `json:"-"`
	Type                    string       `json:"type"`
	WorkoutDate             time.Time    `json:"workout_date"`
	DurationSeconds         int          `json:"duration_seconds"`
	DistanceMeter           *string      `json:"distance_meter,omitempty"`
	Calories                *int         `json:"calories,omitempty"`
	Notes                   string       `json:"notes"`
	AveragePaceSecondsPerKM *int64       `json:"average_pace_seconds_per_km,omitempty"`
	Sets                    []WorkoutSet `json:"sets,omitempty"`
	CreatedAt               time.Time    `json:"created_at"`
	UpdatedAt               time.Time    `json:"updated_at"`
}

type WorkoutInput struct {
	Type            string  `json:"type" validate:"required,max=20"`
	WorkoutDate     string  `json:"workout_date" validate:"required"`
	DurationSeconds int     `json:"duration_seconds" validate:"required,gt=0,lte=604800"`
	DistanceMeter   *string `json:"distance_meter"`
	Calories        *int    `json:"calories" validate:"omitempty,gte=0,lte=50000"`
	Notes           string  `json:"notes" validate:"max=2000"`
}

type Filters struct {
	Type     string
	DateFrom *time.Time
	DateTo   *time.Time
}

type Exercise struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"-"`
	Name        string    `json:"name"`
	MuscleGroup string    `json:"muscle_group"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ExerciseInput struct {
	Name        string `json:"name" validate:"required,max=120"`
	MuscleGroup string `json:"muscle_group" validate:"max=80"`
}

type WorkoutSet struct {
	ID           int64   `json:"id"`
	WorkoutID    int64   `json:"workout_id"`
	ExerciseID   int64   `json:"exercise_id"`
	ExerciseName string  `json:"exercise_name"`
	MuscleGroup  string  `json:"muscle_group"`
	SetNumber    int     `json:"set_number"`
	Weight       *string `json:"weight,omitempty"`
	Reps         int     `json:"reps"`
}

type WorkoutSetInput struct {
	ExerciseID int64   `json:"exercise_id" validate:"required,gt=0"`
	SetNumber  int     `json:"set_number" validate:"required,gt=0,lte=100"`
	Weight     *string `json:"weight"`
	Reps       int     `json:"reps" validate:"required,gt=0,lte=1000"`
}

type RunningSummary struct {
	Year                           int     `json:"year"`
	Month                          int     `json:"month"`
	MonthlyDistanceMeter           string  `json:"monthly_distance_meter"`
	MonthlyWorkoutCount            int64   `json:"monthly_workout_count"`
	LongestRunDistanceMeter        *string `json:"longest_run_distance_meter,omitempty"`
	FastestAveragePaceSecondsPerKM *int64  `json:"fastest_average_pace_seconds_per_km,omitempty"`
}
