BEGIN;

ALTER TABLE transaction_items
    DROP CONSTRAINT IF EXISTS transaction_items_variant_check,
    DROP COLUMN IF EXISTS variant;

COMMIT;
