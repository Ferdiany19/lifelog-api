-- Transactions record positive amounts. Direction is represented by transaction_type.
-- A transfer is one row from account_id to transfer_account_id.
BEGIN;

CREATE TABLE transactions (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    account_id BIGINT NOT NULL,
    category_id BIGINT,
    transfer_account_id BIGINT,
    transaction_type TEXT NOT NULL,
    amount NUMERIC(18, 2) NOT NULL,
    transaction_date TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    description TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT transactions_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT transactions_account_fk FOREIGN KEY (account_id, user_id)
        REFERENCES accounts (id, user_id) ON DELETE RESTRICT,
    CONSTRAINT transactions_category_fk FOREIGN KEY (category_id, user_id)
        REFERENCES categories (id, user_id) ON DELETE RESTRICT,
    CONSTRAINT transactions_transfer_account_fk FOREIGN KEY (transfer_account_id, user_id)
        REFERENCES accounts (id, user_id) ON DELETE RESTRICT,
    CONSTRAINT transactions_type_check CHECK (transaction_type IN ('INCOME', 'EXPENSE', 'TRANSFER')),
    CONSTRAINT transactions_amount_positive CHECK (amount > 0),
    CONSTRAINT transactions_transfer_accounts_differ CHECK (
        transfer_account_id IS NULL OR transfer_account_id <> account_id
    ),
    CONSTRAINT transactions_income_expense_shape CHECK (
        (transaction_type IN ('INCOME', 'EXPENSE') AND category_id IS NOT NULL AND transfer_account_id IS NULL)
        OR
        (transaction_type = 'TRANSFER' AND category_id IS NULL AND transfer_account_id IS NOT NULL)
    )
);

CREATE INDEX transactions_user_date_idx
    ON transactions (user_id, transaction_date DESC);
CREATE INDEX transactions_account_date_idx
    ON transactions (account_id, transaction_date DESC);
CREATE INDEX transactions_category_id_idx ON transactions (category_id);

COMMIT;
