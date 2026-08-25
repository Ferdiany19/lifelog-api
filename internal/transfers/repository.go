package transfers

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type txBeginner interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type PostgresRepository struct {
	db      txBeginner
	queryer queryRower
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: pool, queryer: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, userID int64, transfer Transfer) (Transfer, error) {
	tx, err := r.db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return Transfer{}, fmt.Errorf("begin transfer transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const accountQuery = `
		SELECT id
		FROM accounts
		WHERE user_id = $1
		  AND is_active = TRUE
		  AND id IN ($2, $3)
		ORDER BY id
		FOR UPDATE`
	rows, err := tx.Query(ctx, accountQuery, userID, transfer.SourceAccountID, transfer.DestinationAccountID)
	if err != nil {
		return Transfer{}, fmt.Errorf("lock transfer accounts: %w", err)
	}
	accountCount := 0
	for rows.Next() {
		var accountID int64
		if err := rows.Scan(&accountID); err != nil {
			rows.Close()
			return Transfer{}, fmt.Errorf("scan transfer account: %w", err)
		}
		accountCount++
	}
	rowsErr := rows.Err()
	rows.Close()
	if rowsErr != nil {
		return Transfer{}, fmt.Errorf("lock transfer accounts rows: %w", rowsErr)
	}
	if accountCount != 2 {
		return Transfer{}, ErrInvalidAccounts
	}

	const insertQuery = `
		INSERT INTO transactions (
			user_id, account_id, transfer_account_id, transaction_type,
			amount, transaction_date, description
		)
		VALUES ($1, $2, $3, 'TRANSFER', $4, $5, NULLIF($6, ''))
		RETURNING id, user_id, account_id, transfer_account_id, transaction_type,
		          amount, transaction_date, COALESCE(description, ''), created_at, updated_at`
	created, err := scanTransfer(tx.QueryRow(ctx, insertQuery,
		userID,
		transfer.SourceAccountID,
		transfer.DestinationAccountID,
		transfer.Amount,
		transfer.TransactionDate,
		transfer.Description,
	))
	if err != nil {
		return Transfer{}, fmt.Errorf("insert transfer: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Transfer{}, fmt.Errorf("commit transfer: %w", err)
	}
	return created, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, transferID int64) (Transfer, error) {
	const query = `
		SELECT id, user_id, account_id, transfer_account_id, transaction_type,
		       amount, transaction_date, COALESCE(description, ''), created_at, updated_at
		FROM transactions
		WHERE id = $1
		  AND user_id = $2
		  AND transaction_type = 'TRANSFER'`
	return scanTransfer(r.queryer.QueryRow(ctx, query, transferID, userID))
}

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func scanTransfer(row pgx.Row) (Transfer, error) {
	var transfer Transfer
	err := row.Scan(
		&transfer.ID,
		&transfer.UserID,
		&transfer.SourceAccountID,
		&transfer.DestinationAccountID,
		&transfer.Type,
		&transfer.Amount,
		&transfer.TransactionDate,
		&transfer.Description,
		&transfer.CreatedAt,
		&transfer.UpdatedAt,
	)
	return transfer, err
}
