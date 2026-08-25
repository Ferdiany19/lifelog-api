-- Accounts hold the places where money is stored. Balances are derived from transactions.
BEGIN;

CREATE TABLE accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    name TEXT NOT NULL,
    account_type TEXT NOT NULL,
    currency_code CHAR(3) NOT NULL DEFAULT 'IDR',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT accounts_id_user_id_unique UNIQUE (id, user_id),
    CONSTRAINT accounts_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT accounts_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT accounts_type_check CHECK (account_type IN ('CASH', 'BANK', 'EWALLET', 'CREDIT_CARD', 'INVESTMENT', 'OTHER')),
    CONSTRAINT accounts_currency_code_check CHECK (currency_code ~ '^[A-Z]{3}$'),
    CONSTRAINT accounts_user_name_unique UNIQUE (user_id, name)
);

CREATE INDEX accounts_user_id_idx ON accounts (user_id);

COMMIT;
