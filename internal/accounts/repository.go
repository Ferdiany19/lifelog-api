package accounts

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

func (r *PostgresRepository) Create(ctx context.Context, userID int64, account Account) (Account, error) {
	const query = `
		INSERT INTO accounts (user_id, name, account_type, currency_code, initial_balance, is_active)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, user_id, name, account_type, currency_code, initial_balance, is_active, created_at, updated_at`
	return r.scanAccount(r.pool.QueryRow(ctx, query, userID, account.Name, account.Type, account.Currency, account.InitialBalance, account.IsActive))
}

func (r *PostgresRepository) List(ctx context.Context, userID int64, active *bool) ([]Account, error) {
	const query = `
		SELECT id, user_id, name, account_type, currency_code, initial_balance, is_active, created_at, updated_at
		FROM accounts
		WHERE user_id = $1
		  AND ($2::boolean IS NULL OR is_active = $2)
		ORDER BY name, id`
	rows, err := r.pool.Query(ctx, query, userID, active)
	if err != nil {
		return nil, fmt.Errorf("list accounts: %w", err)
	}
	defer rows.Close()

	accounts := make([]Account, 0)
	for rows.Next() {
		account, scanErr := scanAccountRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan account: %w", scanErr)
		}
		accounts = append(accounts, account)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list accounts rows: %w", err)
	}
	return accounts, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, accountID int64) (Account, error) {
	const query = `
		SELECT id, user_id, name, account_type, currency_code, initial_balance, is_active, created_at, updated_at
		FROM accounts
		WHERE id = $1 AND user_id = $2`
	return r.scanAccount(r.pool.QueryRow(ctx, query, accountID, userID))
}

func (r *PostgresRepository) Update(ctx context.Context, userID, accountID int64, account Account, isActive *bool) (Account, error) {
	const query = `
		UPDATE accounts
		SET name = $3,
		    account_type = $4,
		    currency_code = $5,
		    initial_balance = $6,
		    is_active = COALESCE($7::boolean, is_active),
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, name, account_type, currency_code, initial_balance, is_active, created_at, updated_at`
	return r.scanAccount(r.pool.QueryRow(ctx, query, accountID, userID, account.Name, account.Type, account.Currency, account.InitialBalance, isActive))
}

func (r *PostgresRepository) Deactivate(ctx context.Context, userID, accountID int64) (Account, error) {
	const query = `
		UPDATE accounts
		SET is_active = FALSE, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, name, account_type, currency_code, initial_balance, is_active, created_at, updated_at`
	return r.scanAccount(r.pool.QueryRow(ctx, query, accountID, userID))
}

type accountScanner interface {
	Scan(...any) error
}

func (r *PostgresRepository) scanAccount(row accountScanner) (Account, error) {
	return scanAccountRow(row)
}

func scanAccountRow(row accountScanner) (Account, error) {
	var account Account
	err := row.Scan(
		&account.ID,
		&account.UserID,
		&account.Name,
		&account.Type,
		&account.Currency,
		&account.InitialBalance,
		&account.IsActive,
		&account.CreatedAt,
		&account.UpdatedAt,
	)
	return account, err
}
