package workouts

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{pool: pool} }

const workoutColumns = `id, user_id, type, workout_date, duration_seconds, distance_meter, calories, notes, created_at, updated_at`

func (r *PostgresRepository) Create(ctx context.Context, userID int64, workout Workout) (Workout, error) {
	const query = `INSERT INTO workouts (user_id, type, workout_date, duration_seconds, distance_meter, calories, notes) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING ` + workoutColumns
	return scanWorkout(r.pool.QueryRow(ctx, query, userID, workout.Type, workout.WorkoutDate, workout.DurationSeconds, workout.DistanceMeter, workout.Calories, workout.Notes))
}

func (r *PostgresRepository) List(ctx context.Context, userID int64, filters Filters) ([]Workout, error) {
	const query = `SELECT ` + workoutColumns + ` FROM workouts WHERE user_id=$1 AND ($2='' OR type=$2) AND ($3::timestamptz IS NULL OR workout_date >= $3) AND ($4::timestamptz IS NULL OR workout_date <= $4) ORDER BY workout_date DESC, id DESC`
	rows, err := r.pool.Query(ctx, query, userID, filters.Type, filters.DateFrom, filters.DateTo)
	if err != nil {
		return nil, fmt.Errorf("list workouts: %w", err)
	}
	defer rows.Close()
	items := make([]Workout, 0)
	for rows.Next() {
		workout, scanErr := scanWorkout(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan workout: %w", scanErr)
		}
		items = append(items, workout)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list workout rows: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, workoutID int64) (Workout, error) {
	workout, err := scanWorkout(r.pool.QueryRow(ctx, `SELECT `+workoutColumns+` FROM workouts WHERE id=$1 AND user_id=$2`, workoutID, userID))
	if err != nil {
		return Workout{}, err
	}
	sets, err := r.listSets(ctx, userID, workoutID)
	if err != nil {
		return Workout{}, err
	}
	workout.Sets = sets
	return workout, nil
}

func (r *PostgresRepository) Update(ctx context.Context, userID, workoutID int64, workout Workout) (Workout, error) {
	const query = `UPDATE workouts SET type=$3, workout_date=$4, duration_seconds=$5, distance_meter=$6, calories=$7, notes=$8, updated_at=NOW() WHERE id=$1 AND user_id=$2 RETURNING ` + workoutColumns
	return scanWorkout(r.pool.QueryRow(ctx, query, workoutID, userID, workout.Type, workout.WorkoutDate, workout.DurationSeconds, workout.DistanceMeter, workout.Calories, workout.Notes))
}

func (r *PostgresRepository) Delete(ctx context.Context, userID, workoutID int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM workouts WHERE id=$1 AND user_id=$2`, workoutID, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (r *PostgresRepository) CreateExercise(ctx context.Context, userID int64, exercise Exercise) (Exercise, error) {
	const query = `INSERT INTO exercises (user_id, name, muscle_group) VALUES ($1,$2,$3) ON CONFLICT (user_id, name) DO UPDATE SET muscle_group=EXCLUDED.muscle_group, updated_at=NOW() RETURNING id, user_id, name, muscle_group, created_at, updated_at`
	return scanExercise(r.pool.QueryRow(ctx, query, userID, exercise.Name, exercise.MuscleGroup))
}

func (r *PostgresRepository) ListExercises(ctx context.Context, userID int64) ([]Exercise, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, user_id, name, muscle_group, created_at, updated_at FROM exercises WHERE user_id=$1 ORDER BY name, id`, userID)
	if err != nil {
		return nil, fmt.Errorf("list exercises: %w", err)
	}
	defer rows.Close()
	items := make([]Exercise, 0)
	for rows.Next() {
		exercise, scanErr := scanExercise(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, exercise)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) AddSet(ctx context.Context, userID, workoutID int64, set WorkoutSet) (WorkoutSet, error) {
	const query = `WITH inserted AS (INSERT INTO workout_sets (workout_id, exercise_id, set_number, weight, reps) SELECT w.id, e.id, $4, $5, $6 FROM workouts w JOIN exercises e ON e.id=$3 AND e.user_id=$1 WHERE w.id=$2 AND w.user_id=$1 AND w.type='GYM' RETURNING id, workout_id, exercise_id, set_number, weight, reps) SELECT i.id, i.workout_id, i.exercise_id, e.name, e.muscle_group, i.set_number, i.weight, i.reps FROM inserted i JOIN exercises e ON e.id=i.exercise_id`
	return scanSet(r.pool.QueryRow(ctx, query, userID, workoutID, set.ExerciseID, set.SetNumber, set.Weight, set.Reps))
}

func (r *PostgresRepository) listSets(ctx context.Context, userID, workoutID int64) ([]WorkoutSet, error) {
	const query = `SELECT s.id, s.workout_id, s.exercise_id, e.name, e.muscle_group, s.set_number, s.weight, s.reps FROM workout_sets s JOIN workouts w ON w.id=s.workout_id AND w.user_id=$1 JOIN exercises e ON e.id=s.exercise_id WHERE s.workout_id=$2 ORDER BY e.name, s.set_number, s.id`
	rows, err := r.pool.Query(ctx, query, userID, workoutID)
	if err != nil {
		return nil, fmt.Errorf("list workout sets: %w", err)
	}
	defer rows.Close()
	items := make([]WorkoutSet, 0)
	for rows.Next() {
		set, scanErr := scanSet(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		items = append(items, set)
	}
	return items, rows.Err()
}

func (r *PostgresRepository) RunningSummary(ctx context.Context, userID int64, year, month int) (RunningSummary, error) {
	start := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)
	const query = `SELECT COALESCE(SUM(distance_meter) FILTER (WHERE workout_date >= $2 AND workout_date < $3), 0), COUNT(*) FILTER (WHERE workout_date >= $2 AND workout_date < $3), MAX(distance_meter), ROUND(MIN(duration_seconds * 1000.0 / NULLIF(distance_meter, 0)) FILTER (WHERE distance_meter >= 1000))::bigint FROM workouts WHERE user_id=$1 AND type='RUNNING'`
	summary := RunningSummary{Year: year, Month: month}
	err := r.pool.QueryRow(ctx, query, userID, start, end).Scan(&summary.MonthlyDistanceMeter, &summary.MonthlyWorkoutCount, &summary.LongestRunDistanceMeter, &summary.FastestAveragePaceSecondsPerKM)
	return summary, err
}

type scanner interface{ Scan(...any) error }

func scanWorkout(row scanner) (Workout, error) {
	var workout Workout
	err := row.Scan(&workout.ID, &workout.UserID, &workout.Type, &workout.WorkoutDate, &workout.DurationSeconds, &workout.DistanceMeter, &workout.Calories, &workout.Notes, &workout.CreatedAt, &workout.UpdatedAt)
	return workout, err
}
func scanExercise(row scanner) (Exercise, error) {
	var exercise Exercise
	err := row.Scan(&exercise.ID, &exercise.UserID, &exercise.Name, &exercise.MuscleGroup, &exercise.CreatedAt, &exercise.UpdatedAt)
	return exercise, err
}
func scanSet(row scanner) (WorkoutSet, error) {
	var set WorkoutSet
	err := row.Scan(&set.ID, &set.WorkoutID, &set.ExerciseID, &set.ExerciseName, &set.MuscleGroup, &set.SetNumber, &set.Weight, &set.Reps)
	return set, err
}
