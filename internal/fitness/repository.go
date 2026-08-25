package fitness

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"math/big"
)

type PostgresRepository struct{ pool *pgxpool.Pool }

func NewRepository(pool *pgxpool.Pool) *PostgresRepository { return &PostgresRepository{pool: pool} }

const measurementColumns = `id, user_id, measurement_date, weight, body_fat, waist, chest, arm, hip, created_at, updated_at`

func (r *PostgresRepository) Create(ctx context.Context, userID int64, m Measurement) (Measurement, error) {
	return r.scan(r.pool.QueryRow(ctx, `INSERT INTO body_measurements (user_id, measurement_date, weight, body_fat, waist, chest, arm, hip) VALUES ($1,$2,$3,$4,$5,$6,$7,$8) RETURNING `+measurementColumns, userID, m.MeasurementDate, m.Weight, m.BodyFat, m.Waist, m.Chest, m.Arm, m.Hip))
}
func (r *PostgresRepository) List(ctx context.Context, userID int64) (ListResult, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+measurementColumns+` FROM body_measurements WHERE user_id = $1 ORDER BY measurement_date DESC, id DESC`, userID)
	if err != nil {
		return ListResult{}, fmt.Errorf("list measurements: %w", err)
	}
	defer rows.Close()
	items := make([]Measurement, 0)
	for rows.Next() {
		m, scanErr := scanMeasurementRow(rows)
		if scanErr != nil {
			return ListResult{}, scanErr
		}
		items = append(items, m)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, err
	}
	return ListResult{Items: items, WeightTrend: calculateWeightTrend(items)}, nil
}
func (r *PostgresRepository) Get(ctx context.Context, userID, id int64) (Measurement, error) {
	return r.scan(r.pool.QueryRow(ctx, `SELECT `+measurementColumns+` FROM body_measurements WHERE id = $1 AND user_id = $2`, id, userID))
}
func (r *PostgresRepository) Update(ctx context.Context, userID, id int64, m Measurement) (Measurement, error) {
	return r.scan(r.pool.QueryRow(ctx, `UPDATE body_measurements SET measurement_date=$3, weight=$4, body_fat=$5, waist=$6, chest=$7, arm=$8, hip=$9, updated_at=NOW() WHERE id=$1 AND user_id=$2 RETURNING `+measurementColumns, id, userID, m.MeasurementDate, m.Weight, m.BodyFat, m.Waist, m.Chest, m.Arm, m.Hip))
}
func (r *PostgresRepository) Delete(ctx context.Context, userID, id int64) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM body_measurements WHERE id=$1 AND user_id=$2`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

type scanner interface{ Scan(...any) error }

func (r *PostgresRepository) scan(row scanner) (Measurement, error) { return scanMeasurementRow(row) }
func scanMeasurementRow(row scanner) (Measurement, error) {
	var m Measurement
	err := row.Scan(&m.ID, &m.UserID, &m.MeasurementDate, &m.Weight, &m.BodyFat, &m.Waist, &m.Chest, &m.Arm, &m.Hip, &m.CreatedAt, &m.UpdatedAt)
	return m, err
}
func calculateWeightTrend(items []Measurement) WeightTrend {
	weights := make([]Measurement, 0)
	for _, m := range items {
		if m.Weight != nil {
			weights = append(weights, m)
		}
	}
	if len(weights) == 0 {
		return WeightTrend{RecentTrend: "NO_DATA"}
	}
	current, start := weights[0].Weight, weights[len(weights)-1].Weight
	diff := new(big.Rat)
	currentRat, _ := new(big.Rat).SetString(*current)
	startRat, _ := new(big.Rat).SetString(*start)
	diff.Sub(currentRat, startRat)
	difference := diff.FloatString(2)
	trend := "STABLE"
	if diff.Sign() > 0 {
		trend = "UP"
	} else if diff.Sign() < 0 {
		trend = "DOWN"
	}
	return WeightTrend{CurrentWeight: current, StartingWeight: start, Difference: &difference, RecentTrend: trend}
}
