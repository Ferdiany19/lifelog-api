package workouts

import (
	"context"
	"errors"
	"math/big"
	"regexp"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNotFound         = errors.New("workout not found")
	ErrInvalidInput     = errors.New("invalid workout input")
	ErrInvalidReference = errors.New("invalid workout reference")
)

var decimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)
var validTypes = map[string]struct{}{TypeRunning: {}, TypeWalking: {}, TypeGym: {}, TypeCycling: {}, TypeOther: {}}

type Repository interface {
	Create(context.Context, int64, Workout) (Workout, error)
	List(context.Context, int64, Filters) ([]Workout, error)
	Get(context.Context, int64, int64) (Workout, error)
	Update(context.Context, int64, int64, Workout) (Workout, error)
	Delete(context.Context, int64, int64) error
	CreateExercise(context.Context, int64, Exercise) (Exercise, error)
	ListExercises(context.Context, int64) ([]Exercise, error)
	AddSet(context.Context, int64, int64, WorkoutSet) (WorkoutSet, error)
	RunningSummary(context.Context, int64, int, int) (RunningSummary, error)
}

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, validate: validator.New()}
}

func (s *Service) Create(ctx context.Context, userID int64, input WorkoutInput) (Workout, error) {
	workout, err := normalizeWorkout(s.validate, input)
	if err != nil {
		return Workout{}, err
	}
	created, err := s.repository.Create(ctx, userID, workout)
	return withPace(created), err
}
func (s *Service) List(ctx context.Context, userID int64, filters Filters) ([]Workout, error) {
	items, err := s.repository.List(ctx, userID, filters)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i] = withPace(items[i])
	}
	return items, nil
}
func (s *Service) Get(ctx context.Context, userID, workoutID int64) (Workout, error) {
	workout, err := s.repository.Get(ctx, userID, workoutID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Workout{}, ErrNotFound
	}
	return withPace(workout), err
}
func (s *Service) Update(ctx context.Context, userID, workoutID int64, input WorkoutInput) (Workout, error) {
	workout, err := normalizeWorkout(s.validate, input)
	if err != nil {
		return Workout{}, err
	}
	updated, err := s.repository.Update(ctx, userID, workoutID, workout)
	if errors.Is(err, pgx.ErrNoRows) {
		return Workout{}, ErrNotFound
	}
	return withPace(updated), err
}
func (s *Service) Delete(ctx context.Context, userID, workoutID int64) error {
	err := s.repository.Delete(ctx, userID, workoutID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}
func (s *Service) CreateExercise(ctx context.Context, userID int64, input ExerciseInput) (Exercise, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.MuscleGroup = strings.TrimSpace(input.MuscleGroup)
	if s.validate.Struct(input) != nil {
		return Exercise{}, ErrInvalidInput
	}
	return s.repository.CreateExercise(ctx, userID, Exercise{Name: input.Name, MuscleGroup: input.MuscleGroup})
}
func (s *Service) ListExercises(ctx context.Context, userID int64) ([]Exercise, error) {
	return s.repository.ListExercises(ctx, userID)
}
func (s *Service) AddSet(ctx context.Context, userID, workoutID int64, input WorkoutSetInput) (WorkoutSet, error) {
	if s.validate.Struct(input) != nil {
		return WorkoutSet{}, ErrInvalidInput
	}
	set := WorkoutSet{ExerciseID: input.ExerciseID, SetNumber: input.SetNumber, Reps: input.Reps}
	if input.Weight != nil {
		weight, err := normalizeNonNegativeDecimal(*input.Weight, 2000)
		if err != nil {
			return WorkoutSet{}, ErrInvalidInput
		}
		set.Weight = &weight
	}
	created, err := s.repository.AddSet(ctx, userID, workoutID, set)
	if errors.Is(err, pgx.ErrNoRows) {
		return WorkoutSet{}, ErrInvalidReference
	}
	return created, err
}
func (s *Service) RunningSummary(ctx context.Context, userID int64, year, month int) (RunningSummary, error) {
	if year < 2000 || year > 2200 || month < 1 || month > 12 {
		return RunningSummary{}, ErrInvalidInput
	}
	return s.repository.RunningSummary(ctx, userID, year, month)
}

func normalizeWorkout(validate *validator.Validate, input WorkoutInput) (Workout, error) {
	input.Type = strings.ToUpper(strings.TrimSpace(input.Type))
	input.WorkoutDate = strings.TrimSpace(input.WorkoutDate)
	input.Notes = strings.TrimSpace(input.Notes)
	if validate.Struct(input) != nil {
		return Workout{}, ErrInvalidInput
	}
	if _, ok := validTypes[input.Type]; !ok {
		return Workout{}, ErrInvalidInput
	}
	workoutDate, err := time.Parse(time.RFC3339, input.WorkoutDate)
	if err != nil {
		if workoutDate, err = time.ParseInLocation("2006-01-02", input.WorkoutDate, time.UTC); err != nil {
			return Workout{}, ErrInvalidInput
		}
	}
	var distance *string
	if input.DistanceMeter != nil {
		normalized, err := normalizeNonNegativeDecimal(*input.DistanceMeter, 1000000)
		if err != nil {
			return Workout{}, ErrInvalidInput
		}
		distance = &normalized
	}
	if input.Type == TypeRunning && distance == nil {
		return Workout{}, ErrInvalidInput
	}
	return Workout{Type: input.Type, WorkoutDate: workoutDate.UTC(), DurationSeconds: input.DurationSeconds, DistanceMeter: distance, Calories: input.Calories, Notes: input.Notes}, nil
}

func normalizeNonNegativeDecimal(value string, maximum int64) (string, error) {
	value = strings.TrimSpace(value)
	if !decimalPattern.MatchString(value) {
		return "", ErrInvalidInput
	}
	number, ok := new(big.Rat).SetString(value)
	if !ok || number.Sign() < 0 || number.Cmp(new(big.Rat).SetInt64(maximum)) > 0 {
		return "", ErrInvalidInput
	}
	return number.FloatString(2), nil
}
func withPace(workout Workout) Workout {
	workout.AveragePaceSecondsPerKM = AveragePaceSecondsPerKM(workout.DurationSeconds, workout.DistanceMeter)
	return workout
}
func AveragePaceSecondsPerKM(durationSeconds int, distanceMeter *string) *int64 {
	if durationSeconds <= 0 || distanceMeter == nil {
		return nil
	}
	distance, ok := new(big.Rat).SetString(*distanceMeter)
	if !ok || distance.Sign() <= 0 {
		return nil
	}
	pace := new(big.Rat).Quo(new(big.Rat).SetInt64(int64(durationSeconds*1000)), distance)
	rounded := new(big.Int).Quo(new(big.Int).Add(pace.Num(), new(big.Int).Quo(pace.Denom(), big.NewInt(2))), pace.Denom())
	value := rounded.Int64()
	return &value
}
