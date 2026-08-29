BEGIN;

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    login_identifier VARCHAR(50) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('admin', 'owner', 'cashier')),
    status VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'inactive')),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE categories (
    id SERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE products (
    id SERIAL PRIMARY KEY,
    category_id INT NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    name VARCHAR(100) NOT NULL,
    price BIGINT NOT NULL CHECK (price >= 0),
    availability_status VARCHAR(20) NOT NULL DEFAULT 'available'
        CHECK (availability_status IN ('available', 'sold_out')),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE TABLE transactions (
    id SERIAL PRIMARY KEY,
    transaction_number VARCHAR(50) UNIQUE NOT NULL,
    cashier_id INT REFERENCES users(id) ON DELETE SET NULL,
    cashier_name_snapshot VARCHAR(100) NOT NULL,
    customer_name VARCHAR(100) NOT NULL,
    order_type VARCHAR(20) NOT NULL CHECK (order_type IN ('dine_in', 'takeaway')),
    payment_method VARCHAR(20) NOT NULL CHECK (payment_method IN ('cash', 'qris', 'transfer')),
    total BIGINT NOT NULL CHECK (total >= 0),
    cash_received BIGINT NOT NULL DEFAULT 0 CHECK (cash_received >= 0),
    change_amount BIGINT NOT NULL DEFAULT 0 CHECK (change_amount >= 0),
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    CONSTRAINT transactions_payment_amount_check CHECK (
        (
            payment_method = 'cash'
            AND cash_received >= total
            AND change_amount = cash_received - total
        )
        OR
        (
            payment_method IN ('qris', 'transfer')
            AND cash_received = 0
            AND change_amount = 0
        )
    )
);

CREATE TABLE transaction_items (
    id SERIAL PRIMARY KEY,
    transaction_id INT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
    product_id INT REFERENCES products(id) ON DELETE SET NULL,
    product_name_snapshot VARCHAR(100) NOT NULL,
    quantity INT NOT NULL CHECK (quantity > 0),
    unit_price BIGINT NOT NULL CHECK (unit_price >= 0),
    subtotal BIGINT NOT NULL CHECK (subtotal >= 0),
    CONSTRAINT transaction_items_subtotal_calculation_check CHECK (subtotal = unit_price * quantity)
);

CREATE INDEX products_category_id_idx ON products (category_id);
CREATE INDEX transactions_cashier_id_idx ON transactions (cashier_id);
CREATE INDEX transactions_created_at_idx ON transactions (created_at);
CREATE INDEX transaction_items_transaction_id_idx ON transaction_items (transaction_id);
CREATE INDEX transaction_items_product_id_idx ON transaction_items (product_id);

COMMIT;
