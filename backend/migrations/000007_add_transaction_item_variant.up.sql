BEGIN;

ALTER TABLE transaction_items
    ADD COLUMN variant VARCHAR(16) NOT NULL DEFAULT 'unspecified';

ALTER TABLE transaction_items
    ADD CONSTRAINT transaction_items_variant_check
    CHECK (variant IN ('ice', 'hot', 'unspecified'));

-- Rows created before this migration remain explicitly unknown. New checkout
-- writes always provide ice/hot, and direct inserts must also be explicit.
ALTER TABLE transaction_items
    ALTER COLUMN variant DROP DEFAULT;

COMMIT;
