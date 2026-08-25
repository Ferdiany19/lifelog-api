-- Optional category icon metadata. Existing categories remain valid with a NULL icon.
BEGIN;

ALTER TABLE categories
    ADD COLUMN icon TEXT;

COMMIT;
