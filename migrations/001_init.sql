-- Create source_type enum (extensible)
CREATE TYPE source_type AS ENUM ('game', 'server', 'payment');

-- Users table with balance
CREATE TABLE IF NOT EXISTS users (
    id         BIGINT PRIMARY KEY,
    balance    NUMERIC(18, 2) NOT NULL DEFAULT 0.00,
    updated_at TIMESTAMPTZ    NOT NULL DEFAULT NOW(),
    CONSTRAINT balance_non_negative CHECK (balance >= 0)
);

-- Transactions table
CREATE TABLE IF NOT EXISTS transactions (
    id             BIGSERIAL    PRIMARY KEY,
    transaction_id VARCHAR(255) NOT NULL UNIQUE,
    user_id        BIGINT       NOT NULL REFERENCES users(id),
    state          VARCHAR(10)  NOT NULL,
    amount         NUMERIC(18, 2) NOT NULL,
    source_type    source_type  NOT NULL,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_transactions_transaction_id ON transactions(transaction_id);

-- Predefined users with zero balance
INSERT INTO users (id, balance) VALUES
    (1, 0.00),
    (2, 0.00),
    (3, 0.00)
ON CONFLICT (id) DO NOTHING;
