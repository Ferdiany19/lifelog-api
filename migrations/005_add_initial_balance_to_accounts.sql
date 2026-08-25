-- Initial account balance is retained as account metadata and uses exact numeric arithmetic.
BEGIN;

ALTER TABLE accounts
    ADD COLUMN initial_balance NUMERIC(18, 2) NOT NULL DEFAULT 0;

COMMIT;
