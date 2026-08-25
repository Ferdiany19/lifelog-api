package fitness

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

var measurementDecimalPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

var (
	ErrNotFound     = errors.New("measurement not found")
	ErrInvalidInput = errors.New("invalid measurement input")
)

type Repository interface {
	Create(context.Context, int64, Measurement) (Measurement, error)
	List(context.Context, int64) (ListResult, error)
	Get(context.Context, int64, int64) (Measurement, error)
	Update(context.Context, int64, int64, Measurement) (Measurement, error)
	Delete(context.Context, int64, int64) error
}

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, validate: validator.New()}
}
func (s *Service) Create(ctx context.Context, userID int64, input MeasurementInput) (Measurement, error) {
	m, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Measurement{}, err
	}
	return s.repository.Create(ctx, userID, m)
}
func (s *Service) List(ctx context.Context, userID int64) (ListResult, error) {
	return s.repository.List(ctx, userID)
}
func (s *Service) Get(ctx context.Context, userID, id int64) (Measurement, error) {
	m, err := s.repository.Get(ctx, userID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Measurement{}, ErrNotFound
	}
	return m, err
}
func (s *Service) Update(ctx context.Context, userID, id int64, input MeasurementInput) (Measurement, error) {
	m, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Measurement{}, err
	}
	updated, err := s.repository.Update(ctx, userID, id, m)
	if errors.Is(err, pgx.ErrNoRows) {
		return Measurement{}, ErrNotFound
	}
	return updated, err
}
func (s *Service) Delete(ctx context.Context, userID, id int64) error {
	err := s.repository.Delete(ctx, userID, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func normalizeAndValidate(validate *validator.Validate, input MeasurementInput) (Measurement, error) {
	input.MeasurementDate = strings.TrimSpace(input.MeasurementDate)
	if validate.Struct(input) != nil {
		return Measurement{}, ErrInvalidInput
	}
	date, err := time.Parse("2006-01-02", input.MeasurementDate)
	if err != nil {
		return Measurement{}, ErrInvalidInput
	}
	values := []*string{input.Weight, input.BodyFat, input.Waist, input.Chest, input.Arm, input.Hip}
	for i, value := range values {
		if value == nil {
			continue
		}
		normalized, err := normalizeDecimal(*value, i)
		if err != nil {
			return Measurement{}, ErrInvalidInput
		}
		*value = normalized
	}
	if len(values) == 0 || allNil(values) {
		return Measurement{}, ErrInvalidInput
	}
	return Measurement{MeasurementDate: date, Weight: input.Weight, BodyFat: input.BodyFat, Waist: input.Waist, Chest: input.Chest, Arm: input.Arm, Hip: input.Hip}, nil
}

func allNil(values []*string) bool {
	for _, value := range values {
		if value != nil {
			return false
		}
	}
	return true
}
func normalizeDecimal(value string, field int) (string, error) {
	v := strings.TrimSpace(value)
	if v == "" || !measurementDecimalPattern.MatchString(v) {
		return "", ErrInvalidInput
	}
	n, ok := new(big.Rat).SetString(v)
	if !ok || n.Sign() <= 0 || strings.ContainsAny(v, "eE") {
		return "", ErrInvalidInput
	}
	limits := []float64{500, 100, 300, 300, 150, 300}
	max := new(big.Rat).SetFloat64(limits[field])
	if n.Cmp(max) > 0 {
		return "", ErrInvalidInput
	}
	if len(strings.Split(v, ".")) == 2 && len(strings.Split(v, ".")[1]) > 2 {
		return "", ErrInvalidInput
	}
	return n.FloatString(2), nil
}
