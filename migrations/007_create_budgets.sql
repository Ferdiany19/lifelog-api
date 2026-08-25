-- Monthly expense budgets. Spent amounts are derived from expense transactions.
BEGIN;

CREATE TABLE budgets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    category_id BIGINT NOT NULL,
    budget_year INTEGER NOT NULL,
    budget_month SMALLINT NOT NULL,
    amount NUMERIC(18, 2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT budgets_id_user_id_unique UNIQUE (id, user_id),
    CONSTRAINT budgets_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT budgets_category_fk FOREIGN KEY (category_id, user_id)
        REFERENCES categories (id, user_id) ON DELETE RESTRICT,
    CONSTRAINT budgets_year_check CHECK (budget_year BETWEEN 2000 AND 9999),
    CONSTRAINT budgets_month_check CHECK (budget_month BETWEEN 1 AND 12),
    CONSTRAINT budgets_amount_positive CHECK (amount > 0),
    CONSTRAINT budgets_period_unique UNIQUE (user_id, category_id, budget_year, budget_month)
);

CREATE INDEX budgets_user_period_idx
    ON budgets (user_id, budget_year, budget_month);

COMMIT;
