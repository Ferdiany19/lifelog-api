-- Categories classify income and expense transactions and may be nested.
BEGIN;

CREATE TABLE categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL,
    parent_id BIGINT,
    name TEXT NOT NULL,
    category_type TEXT NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT categories_id_user_id_unique UNIQUE (id, user_id),
    CONSTRAINT categories_user_fk FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT categories_parent_fk FOREIGN KEY (parent_id, user_id)
        REFERENCES categories (id, user_id) ON DELETE RESTRICT,
    CONSTRAINT categories_name_not_blank CHECK (btrim(name) <> ''),
    CONSTRAINT categories_type_check CHECK (category_type IN ('INCOME', 'EXPENSE')),
    CONSTRAINT categories_not_own_parent CHECK (parent_id IS NULL OR parent_id <> id)
);

CREATE UNIQUE INDEX categories_user_parent_name_unique
    ON categories (user_id, COALESCE(parent_id, 0), lower(name));
CREATE INDEX categories_user_id_idx ON categories (user_id);
CREATE INDEX categories_parent_id_idx ON categories (parent_id);

COMMIT;
