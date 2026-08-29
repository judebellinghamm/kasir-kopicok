BEGIN;

ALTER TABLE products
    ADD COLUMN stock INT NOT NULL DEFAULT 0 CHECK (stock >= 0);

ALTER TABLE products
    DROP CONSTRAINT products_price_check,
    ADD CONSTRAINT products_price_check CHECK (price > 0);

COMMIT;
