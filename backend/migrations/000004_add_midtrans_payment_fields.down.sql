BEGIN;

ALTER TABLE transactions
    DROP CONSTRAINT transactions_midtrans_fields_check,
    DROP CONSTRAINT transactions_midtrans_order_id_key,
    DROP CONSTRAINT transactions_payment_status_check,
    DROP COLUMN snap_token_url,
    DROP COLUMN midtrans_order_id,
    DROP COLUMN payment_status;

COMMIT;
