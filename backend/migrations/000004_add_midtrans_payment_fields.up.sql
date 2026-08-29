BEGIN;

ALTER TABLE transactions
    ADD COLUMN payment_status VARCHAR(20) NOT NULL DEFAULT 'paid',
    ADD COLUMN midtrans_order_id VARCHAR(50),
    ADD COLUMN snap_token_url TEXT;

-- Transactions created before the gateway integration were already treated as
-- completed records. Preserve that status and give legacy non-cash rows a
-- stable Midtrans-compatible order identifier.
UPDATE transactions
SET midtrans_order_id = transaction_number
WHERE payment_method IN ('qris', 'transfer');

ALTER TABLE transactions
    ADD CONSTRAINT transactions_payment_status_check CHECK (
        payment_status IN ('pending', 'paid', 'failed', 'expired', 'cancelled', 'refunded')
    ),
    ADD CONSTRAINT transactions_midtrans_order_id_key UNIQUE (midtrans_order_id),
    ADD CONSTRAINT transactions_midtrans_fields_check CHECK (
        (
            payment_method = 'cash'
            AND payment_status = 'paid'
            AND midtrans_order_id IS NULL
            AND snap_token_url IS NULL
        )
        OR
        (
            payment_method IN ('qris', 'transfer')
            AND midtrans_order_id IS NOT NULL
        )
    );

COMMIT;
