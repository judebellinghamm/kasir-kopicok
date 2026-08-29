BEGIN;

ALTER TABLE transactions
    DROP COLUMN idempotency_key;

COMMIT;
