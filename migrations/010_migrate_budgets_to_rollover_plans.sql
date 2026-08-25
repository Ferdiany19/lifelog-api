-- Replaces legacy one-month budget rows with recurring budget plans and versions.
-- This migration intentionally preserves legacy rows for audit/recovery; do not run it
-- against a shared database without reviewing and approving the target first.
BEGIN;

ALTER TABLE budgets RENAME TO legacy_budgets;

CREATE TABLE budgets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL,
    period_type TEXT NOT NULL,
    starts_on DATE NOT NULL,
    ends_on DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT budgets_category_fk FOREIGN KEY (category_id, user_id)
        REFERENCES categories(id, user_id) ON DELETE RESTRICT,
    CONSTRAINT budgets_period_type_check CHECK (period_type IN ('DAILY', 'WEEKLY', 'MONTHLY')),
    CONSTRAINT budgets_date_range_check CHECK (ends_on IS NULL OR ends_on >= starts_on)
);

CREATE TABLE budget_versions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    budget_id BIGINT NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    effective_from DATE NOT NULL,
    amount NUMERIC(18,2) NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT budget_versions_effective_unique UNIQUE (budget_id, effective_from)
);

CREATE INDEX budgets_user_active_idx ON budgets (user_id, starts_on, ends_on);
CREATE INDEX budget_versions_budget_effective_idx ON budget_versions (budget_id, effective_from DESC);

WITH copied AS (
    INSERT INTO budgets (user_id, category_id, period_type, starts_on, ends_on, created_at, updated_at)
    SELECT user_id, category_id, 'MONTHLY', make_date(budget_year, budget_month, 1),
           (make_date(budget_year, budget_month, 1) + INTERVAL '1 month - 1 day')::date,
           created_at, updated_at
    FROM legacy_budgets
    RETURNING id, starts_on
)
INSERT INTO budget_versions (budget_id, effective_from, amount)
SELECT copied.id, copied.starts_on, legacy_budgets.amount
FROM copied
JOIN legacy_budgets ON legacy_budgets.user_id = (SELECT user_id FROM budgets WHERE id = copied.id)
    AND legacy_budgets.category_id = (SELECT category_id FROM budgets WHERE id = copied.id)
    AND make_date(legacy_budgets.budget_year, legacy_budgets.budget_month, 1) = copied.starts_on;

COMMIT;
