package workouts

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
)

type fakeRepository struct {
	workouts map[int64]Workout
	owners   map[int64]int64
	nextID   int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{workouts: make(map[int64]Workout), owners: make(map[int64]int64), nextID: 1}
}
func (f *fakeRepository) Create(_ context.Context, userID int64, workout Workout) (Workout, error) {
	workout.ID = f.nextID
	workout.UserID = userID
	f.nextID++
	f.workouts[workout.ID] = workout
	f.owners[workout.ID] = userID
	return workout, nil
}
func (f *fakeRepository) List(_ context.Context, userID int64, _ Filters) ([]Workout, error) {
	items := make([]Workout, 0)
	for id, workout := range f.workouts {
		if f.owners[id] == userID {
			items = append(items, workout)
		}
	}
	return items, nil
}
func (f *fakeRepository) Get(_ context.Context, userID, workoutID int64) (Workout, error) {
	if f.owners[workoutID] != userID {
		return Workout{}, pgx.ErrNoRows
	}
	return f.workouts[workoutID], nil
}
func (f *fakeRepository) Update(_ context.Context, userID, workoutID int64, workout Workout) (Workout, error) {
	if f.owners[workoutID] != userID {
		return Workout{}, pgx.ErrNoRows
	}
	workout.ID = workoutID
	workout.UserID = userID
	f.workouts[workoutID] = workout
	return workout, nil
}
func (f *fakeRepository) Delete(_ context.Context, userID, workoutID int64) error {
	if f.owners[workoutID] != userID {
		return pgx.ErrNoRows
	}
	delete(f.workouts, workoutID)
	delete(f.owners, workoutID)
	return nil
}
func (f *fakeRepository) CreateExercise(_ context.Context, userID int64, exercise Exercise) (Exercise, error) {
	exercise.ID = 1
	exercise.UserID = userID
	return exercise, nil
}
func (f *fakeRepository) ListExercises(context.Context, int64) ([]Exercise, error) {
	return []Exercise{}, nil
}
func (f *fakeRepository) AddSet(_ context.Context, userID, workoutID int64, set WorkoutSet) (WorkoutSet, error) {
	if f.owners[workoutID] != userID {
		return WorkoutSet{}, pgx.ErrNoRows
	}
	set.ID = 1
	set.WorkoutID = workoutID
	return set, nil
}
func (f *fakeRepository) RunningSummary(_ context.Context, _ int64, year, month int) (RunningSummary, error) {
	return RunningSummary{Year: year, Month: month, MonthlyDistanceMeter: "10000.00", MonthlyWorkoutCount: 2}, nil
}

func TestWorkoutCRUDAndOwnership(t *testing.T) {
	repository := newFakeRepository()
	service := NewService(repository)
	ctx := context.Background()
	created, err := service.Create(ctx, 7, WorkoutInput{Type: TypeRunning, WorkoutDate: "2026-08-19", DurationSeconds: 1800, DistanceMeter: stringPointer("5000")})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 || created.AveragePaceSecondsPerKM == nil || *created.AveragePaceSecondsPerKM != 360 {
		t.Fatalf("unexpected created workout: %+v", created)
	}
	if _, err := service.Get(ctx, 8, created.ID); err != ErrNotFound {
		t.Fatalf("cross-user get error=%v, want ErrNotFound", err)
	}
	updated, err := service.Update(ctx, 7, created.ID, WorkoutInput{Type: TypeRunning, WorkoutDate: "2026-08-20", DurationSeconds: 1700, DistanceMeter: stringPointer("5000")})
	if err != nil {
		t.Fatal(err)
	}
	if updated.DurationSeconds != 1700 {
		t.Fatalf("duration=%d", updated.DurationSeconds)
	}
	if err := service.Delete(ctx, 8, created.ID); err != ErrNotFound {
		t.Fatalf("cross-user delete error=%v", err)
	}
	if err := service.Delete(ctx, 7, created.ID); err != nil {
		t.Fatal(err)
	}
}

func TestAveragePaceHandlesZeroDistance(t *testing.T) {
	zero := "0.00"
	if pace := AveragePaceSecondsPerKM(1800, &zero); pace != nil {
		t.Fatalf("pace=%v, want nil", *pace)
	}
	if pace := AveragePaceSecondsPerKM(1800, nil); pace != nil {
		t.Fatalf("pace=%v, want nil", *pace)
	}
}
func TestRunningRequiresDistance(t *testing.T) {
	_, err := NewService(newFakeRepository()).Create(context.Background(), 1, WorkoutInput{Type: TypeRunning, WorkoutDate: "2026-08-19", DurationSeconds: 60})
	if err != ErrInvalidInput {
		t.Fatalf("error=%v", err)
	}
}
func TestRunningSummaryValidation(t *testing.T) {
	service := NewService(newFakeRepository())
	if _, err := service.RunningSummary(context.Background(), 1, 2026, 13); err != ErrInvalidInput {
		t.Fatalf("error=%v", err)
	}
	summary, err := service.RunningSummary(context.Background(), 1, 2026, 8)
	if err != nil || summary.MonthlyWorkoutCount != 2 {
		t.Fatalf("summary=%+v error=%v", summary, err)
	}
}
func stringPointer(value string) *string { return &value }
