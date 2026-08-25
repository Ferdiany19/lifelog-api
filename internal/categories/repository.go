package categories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{pool: pool}
}

func (r *PostgresRepository) Create(ctx context.Context, userID int64, category Category) (Category, error) {
	const query = `
		INSERT INTO categories (user_id, parent_id, name, category_type, icon, is_active)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6)
		RETURNING id, user_id, parent_id, name, category_type, COALESCE(icon, ''), is_active, created_at, updated_at`
	return r.scanCategory(r.pool.QueryRow(ctx, query, userID, category.ParentID, category.Name, category.Type, category.Icon, category.IsActive))
}

func (r *PostgresRepository) List(ctx context.Context, userID int64, active *bool) ([]Category, error) {
	const query = `
		SELECT id, user_id, parent_id, name, category_type, COALESCE(icon, ''), is_active, created_at, updated_at
		FROM categories
		WHERE user_id = $1
		  AND ($2::boolean IS NULL OR is_active = $2)
		ORDER BY parent_id NULLS FIRST, name, id`
	rows, err := r.pool.Query(ctx, query, userID, active)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	items := make([]Category, 0)
	for rows.Next() {
		category, scanErr := scanCategoryRow(rows)
		if scanErr != nil {
			return nil, fmt.Errorf("scan category: %w", scanErr)
		}
		items = append(items, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list categories rows: %w", err)
	}
	return items, nil
}

func (r *PostgresRepository) Get(ctx context.Context, userID, categoryID int64) (Category, error) {
	const query = `
		SELECT id, user_id, parent_id, name, category_type, COALESCE(icon, ''), is_active, created_at, updated_at
		FROM categories
		WHERE id = $1 AND user_id = $2`
	return r.scanCategory(r.pool.QueryRow(ctx, query, categoryID, userID))
}

func (r *PostgresRepository) Update(ctx context.Context, userID, categoryID int64, category Category, isActive *bool) (Category, error) {
	const query = `
		UPDATE categories
		SET parent_id = $3,
		    name = $4,
		    category_type = $5,
		    icon = NULLIF($6, ''),
		    is_active = COALESCE($7::boolean, is_active),
		    updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, parent_id, name, category_type, COALESCE(icon, ''), is_active, created_at, updated_at`
	return r.scanCategory(r.pool.QueryRow(ctx, query, categoryID, userID, category.ParentID, category.Name, category.Type, category.Icon, isActive))
}

func (r *PostgresRepository) Deactivate(ctx context.Context, userID, categoryID int64) (Category, error) {
	const query = `
		UPDATE categories
		SET is_active = FALSE, updated_at = NOW()
		WHERE id = $1 AND user_id = $2
		RETURNING id, user_id, parent_id, name, category_type, COALESCE(icon, ''), is_active, created_at, updated_at`
	return r.scanCategory(r.pool.QueryRow(ctx, query, categoryID, userID))
}

func (r *PostgresRepository) WouldCreateCycle(ctx context.Context, userID, categoryID, parentID int64) (bool, error) {
	const query = `
		WITH RECURSIVE descendants AS (
			SELECT id, parent_id, 0 AS depth
			FROM categories
			WHERE id = $1 AND user_id = $2
			UNION ALL
			SELECT child.id, child.parent_id, descendants.depth + 1
			FROM categories child
			JOIN descendants ON child.parent_id = descendants.id
			WHERE child.user_id = $2 AND descendants.depth < 100
		)
		SELECT EXISTS (SELECT 1 FROM descendants WHERE id = $3)`
	var cycle bool
	if err := r.pool.QueryRow(ctx, query, categoryID, userID, parentID).Scan(&cycle); err != nil {
		return false, fmt.Errorf("check category hierarchy: %w", err)
	}
	return cycle, nil
}

func (r *PostgresRepository) HasChildren(ctx context.Context, userID, categoryID int64) (bool, error) {
	const query = `
		SELECT EXISTS (
			SELECT 1
			FROM categories
			WHERE parent_id = $1 AND user_id = $2
		)`
	var hasChildren bool
	if err := r.pool.QueryRow(ctx, query, categoryID, userID).Scan(&hasChildren); err != nil {
		return false, fmt.Errorf("check category children: %w", err)
	}
	return hasChildren, nil
}

type categoryScanner interface {
	Scan(...any) error
}

func (r *PostgresRepository) scanCategory(row categoryScanner) (Category, error) {
	return scanCategoryRow(row)
}

func scanCategoryRow(row categoryScanner) (Category, error) {
	var category Category
	var parentID sql.NullInt64
	if err := row.Scan(
		&category.ID,
		&category.UserID,
		&parentID,
		&category.Name,
		&category.Type,
		&category.Icon,
		&category.IsActive,
		&category.CreatedAt,
		&category.UpdatedAt,
	); err != nil {
		return Category{}, err
	}
	if parentID.Valid {
		category.ParentID = &parentID.Int64
	}
	return category, nil
}
