package transactions

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, userID int64, transaction Transaction) (Transaction, error) {
	const query = `
		INSERT INTO transactions (user_id, account_id, category_id, transaction_type, amount, transaction_date, description)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''))
		RETURNING id, user_id, account_id, category_id, transaction_type, amount, transaction_date, COALESCE(description, ''), created_at, updated_at`
	return r.scanTransaction(r.pool.QueryRow(ctx, query,
		userID,
		transaction.AccountID,
		transaction.CategoryID,
		transaction.Type,
		transaction.Amount,
		transaction.TransactionDate,
		transaction.Description,
	))
}

func (r *PostgresRepository) List(ctx context.Context, userID int64, filters Filters) (ListResult, error) {
	const query = `
		WITH filtered AS (
			SELECT id, user_id, account_id, category_id, transaction_type, amount,
			       transaction_date, COALESCE(description, '') AS description,
			       created_at, updated_at
			FROM transactions
			WHERE user_id = $1
			  AND transaction_type IN ('INCOME', 'EXPENSE')
			  AND ($2::timestamptz IS NULL OR transaction_date >= $2)
			  AND ($3::timestamptz IS NULL OR transaction_date <= $3)
			  AND ($4::bigint IS NULL OR account_id = $4)
			  AND ($5::bigint IS NULL OR category_id = $5)
			  AND ($6::text IS NULL OR transaction_type = $6)
		)
		SELECT id, user_id, account_id, category_id, transaction_type, amount,
		       transaction_date, description, created_at, updated_at,
		       COUNT(*) OVER() AS total
		FROM filtered
		ORDER BY transaction_date DESC, id DESC
		LIMIT $7 OFFSET $8`
	rows, err := r.pool.Query(ctx, query,
		userID,
		filters.DateFrom,
		filters.DateTo,
		filters.AccountID,
		filters.CategoryID,
		nullableString(filters.Type),
		filters.Limit,
		(filters.Page-1)*filters.Limit,
	)
	if err != nil {
		return ListResult{}, fmt.Errorf("list transactions: %w", err)
	}
	defer rows.Close()

	result := ListResult{Items: make([]Transaction, 0)}
	for rows.Next() {
		transaction, total, scanErr := scanTransactionWithTotal(rows)
		if scanErr != nil {
			return ListResult{}, fmt.Errorf("scan transaction: %w", scanErr)
		}
		result.Items = append(result.Items, transaction)
		result.Total = total
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("list transactions rows: %w", err)
	}
	return result, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, transactionID int64) (Transaction, error) {
	const query = `
		SELECT id, user_id, account_id, category_id, transaction_type, amount,
		       transaction_date, COALESCE(description, ''), created_at, updated_at
		FROM transactions
		WHERE id = $1 AND user_id = $2
		  AND transaction_type IN ('INCOME', 'EXPENSE')`
	return r.scanTransaction(r.pool.QueryRow(ctx, query, transactionID, userID))
}

func (r *PostgresRepository) Update(ctx context.Context, userID, transactionID int64, transaction Transaction) (Transaction, error) {
	const query = `
		UPDATE transactions
		SET account_id = $3,
		    category_id = $4,
		    transaction_type = $5,
		    amount = $6,
		    transaction_date = $7,
		    description = NULLIF($8, ''),
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		  AND transaction_type IN ('INCOME', 'EXPENSE')
		RETURNING id, user_id, account_id, category_id, transaction_type, amount,
		          transaction_date, COALESCE(description, ''), created_at, updated_at`
	return r.scanTransaction(r.pool.QueryRow(ctx, query,
		transactionID,
		userID,
		transaction.AccountID,
		transaction.CategoryID,
		transaction.Type,
		transaction.Amount,
		transaction.TransactionDate,
		transaction.Description,
	))
}

func (r *PostgresRepository) Delete(ctx context.Context, userID, transactionID int64) error {
	const query = `
		DELETE FROM transactions
		WHERE id = $1 AND user_id = $2
		  AND transaction_type IN ('INCOME', 'EXPENSE')`
	commandTag, err := r.pool.Exec(ctx, query, transactionID, userID)
	if err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	if commandTag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

type transactionScanner interface {
	Scan(...any) error
}

func (r *PostgresRepository) scanTransaction(row transactionScanner) (Transaction, error) {
	return scanTransactionRow(row)
}

func scanTransactionRow(row transactionScanner) (Transaction, error) {
	var transaction Transaction
	err := row.Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.AccountID,
		&transaction.CategoryID,
		&transaction.Type,
		&transaction.Amount,
		&transaction.TransactionDate,
		&transaction.Description,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)
	return transaction, err
}

func scanTransactionWithTotal(row transactionScanner) (Transaction, int64, error) {
	var transaction Transaction
	var total int64
	err := row.Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.AccountID,
		&transaction.CategoryID,
		&transaction.Type,
		&transaction.Amount,
		&transaction.TransactionDate,
		&transaction.Description,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
		&total,
	)
	return transaction, total, err
}

func nullableString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
