package fitness

import (
	"context"
	"github.com/go-playground/validator/v10"
	"testing"
	"time"
)

type fakeRepository struct{ items []Measurement }

func (f *fakeRepository) Create(_ context.Context, _ int64, m Measurement) (Measurement, error) {
	m.ID = int64(len(f.items) + 1)
	f.items = append(f.items, m)
	return m, nil
}
func (f *fakeRepository) List(_ context.Context, _ int64) (ListResult, error) {
	return ListResult{Items: f.items}, nil
}
func (f *fakeRepository) Get(context.Context, int64, int64) (Measurement, error) {
	return Measurement{}, nil
}
func (f *fakeRepository) Update(context.Context, int64, int64, Measurement) (Measurement, error) {
	return Measurement{}, nil
}
func (f *fakeRepository) Delete(context.Context, int64, int64) error { return nil }

func TestServiceRejectsUnreasonableMeasurement(t *testing.T) {
	service := NewService(&fakeRepository{})
	_, err := service.Create(context.Background(), 1, MeasurementInput{MeasurementDate: "2026-08-19", Weight: stringPtr("501")})
	if err != ErrInvalidInput {
		t.Fatalf("error=%v, want ErrInvalidInput", err)
	}
}
func TestNormalizeMeasurement(t *testing.T) {
	m, err := normalizeAndValidate(validator.New(), MeasurementInput{MeasurementDate: "2026-08-19", Weight: stringPtr("72.5"), Waist: stringPtr("84")})
	if err != nil {
		t.Fatal(err)
	}
	if *m.Weight != "72.50" || m.MeasurementDate != (time.Date(2026, 8, 19, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("unexpected measurement: %+v", m)
	}
}
func stringPtr(value string) *string { return &value }
