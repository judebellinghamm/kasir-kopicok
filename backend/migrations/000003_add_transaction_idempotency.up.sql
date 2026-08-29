BEGIN;

ALTER TABLE transactions
    ADD COLUMN idempotency_key VARCHAR(100);

UPDATE transactions
SET idempotency_key = 'legacy-' || id
WHERE idempotency_key IS NULL;

ALTER TABLE transactions
    ALTER COLUMN idempotency_key SET NOT NULL,
    ADD CONSTRAINT transactions_idempotency_key_key UNIQUE (idempotency_key);

COMMIT;
