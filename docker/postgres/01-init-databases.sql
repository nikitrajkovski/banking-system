CREATE DATABASE "banking-system-java";
CREATE DATABASE "banking-system-go";

\connect "banking-system-java"

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('CUSTOMER','ADMIN')),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE accounts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    account_number VARCHAR(34) UNIQUE NOT NULL,
    account_type VARCHAR(20) NOT NULL CHECK (account_type IN ('CHECKING','SAVINGS')),
    balance NUMERIC(19,4) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'MKD',
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','FROZEN','CLOSED')),
    version BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES accounts(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('DEPOSIT','WITHDRAWAL','TRANSFER','PURCHASE')),
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('CREDIT','DEBIT')),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'SUCCESS' CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE transfers (
    id BIGSERIAL PRIMARY KEY,
    from_account_id BIGINT NOT NULL REFERENCES accounts(id),
    to_account_id BIGINT NOT NULL REFERENCES accounts(id),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE merchants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE purchases (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES accounts(id),
    merchant_id BIGINT NOT NULL REFERENCES merchants(id),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE fraud_checks (
    id BIGSERIAL PRIMARY KEY,
    transaction_id BIGINT NOT NULL REFERENCES transactions(id),
    risk_score NUMERIC(5,2) NOT NULL,
    decision VARCHAR(20) NOT NULL CHECK (decision IN ('APPROVED','REVIEW','REJECTED')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id BIGINT,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);
CREATE INDEX idx_transfers_from_account_id ON transfers(from_account_id);
CREATE INDEX idx_transfers_to_account_id ON transfers(to_account_id);
CREATE INDEX idx_purchases_account_id ON purchases(account_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

INSERT INTO users (id, first_name, last_name, email, password_hash, role, status)
VALUES
    (1, 'Admin', 'User', 'admin@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'ADMIN', 'ACTIVE'),
    (2, 'Customer', 'One', 'customer@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'CUSTOMER', 'ACTIVE'),
    (3, 'Customer', 'Two', 'customer2@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'CUSTOMER', 'ACTIVE');

INSERT INTO accounts (id, user_id, account_number, account_type, balance, currency, status)
VALUES
    (1, 2, 'ACCJAVA0000000001', 'CHECKING', 25000.0000, 'MKD', 'ACTIVE'),
    (2, 3, 'ACCJAVA0000000002', 'CHECKING', 15000.0000, 'MKD', 'ACTIVE'),
    (3, 2, 'ACCJAVA0000000003', 'SAVINGS', 50000.0000, 'MKD', 'ACTIVE');

INSERT INTO merchants (id, name, category, status)
VALUES
    (1, 'Market One', 'GROCERY', 'ACTIVE'),
    (2, 'Fuel Station', 'FUEL', 'ACTIVE'),
    (3, 'Blocked Shop', 'RETAIL', 'INACTIVE');

INSERT INTO transactions (id, account_id, type, direction, amount, currency, status, reference, description, created_at)
VALUES
    (1, 1, 'DEPOSIT', 'CREDIT', 25000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000101', 'Initial seed deposit', NOW() - INTERVAL '10 days'),
    (2, 2, 'DEPOSIT', 'CREDIT', 15000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000102', 'Initial seed deposit', NOW() - INTERVAL '10 days'),
    (3, 3, 'DEPOSIT', 'CREDIT', 50000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000103', 'Initial seed deposit', NOW() - INTERVAL '10 days');

SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('accounts_id_seq', (SELECT MAX(id) FROM accounts));
SELECT setval('merchants_id_seq', (SELECT MAX(id) FROM merchants));
SELECT setval('transactions_id_seq', (SELECT MAX(id) FROM transactions));

\connect "banking-system-go"

CREATE TABLE users (
    id BIGSERIAL PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    role VARCHAR(20) NOT NULL CHECK (role IN ('CUSTOMER','ADMIN')),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE accounts (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id),
    account_number VARCHAR(34) UNIQUE NOT NULL,
    account_type VARCHAR(20) NOT NULL CHECK (account_type IN ('CHECKING','SAVINGS')),
    balance NUMERIC(19,4) NOT NULL DEFAULT 0,
    currency VARCHAR(3) NOT NULL DEFAULT 'MKD',
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE' CHECK (status IN ('ACTIVE','FROZEN','CLOSED')),
    version BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE transactions (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES accounts(id),
    type VARCHAR(20) NOT NULL CHECK (type IN ('DEPOSIT','WITHDRAWAL','TRANSFER','PURCHASE')),
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('CREDIT','DEBIT')),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'SUCCESS' CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE transfers (
    id BIGSERIAL PRIMARY KEY,
    from_account_id BIGINT NOT NULL REFERENCES accounts(id),
    to_account_id BIGINT NOT NULL REFERENCES accounts(id),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE merchants (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    category VARCHAR(100),
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE purchases (
    id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL REFERENCES accounts(id),
    merchant_id BIGINT NOT NULL REFERENCES merchants(id),
    amount NUMERIC(19,4) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status VARCHAR(20) NOT NULL CHECK (status IN ('PENDING','SUCCESS','FAILED')),
    reference UUID NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE fraud_checks (
    id BIGSERIAL PRIMARY KEY,
    transaction_id BIGINT NOT NULL REFERENCES transactions(id),
    risk_score NUMERIC(5,2) NOT NULL,
    decision VARCHAR(20) NOT NULL CHECK (decision IN ('APPROVED','REVIEW','REJECTED')),
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE audit_logs (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    action VARCHAR(100) NOT NULL,
    entity_type VARCHAR(50) NOT NULL,
    entity_id BIGINT,
    metadata JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);
CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);
CREATE INDEX idx_transfers_from_account_id ON transfers(from_account_id);
CREATE INDEX idx_transfers_to_account_id ON transfers(to_account_id);
CREATE INDEX idx_purchases_account_id ON purchases(account_id);
CREATE INDEX idx_audit_logs_user_id ON audit_logs(user_id);
CREATE INDEX idx_audit_logs_created_at ON audit_logs(created_at);

INSERT INTO users (id, first_name, last_name, email, password_hash, role, status)
VALUES
    (1, 'Admin', 'User', 'admin@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'ADMIN', 'ACTIVE'),
    (2, 'Customer', 'One', 'customer@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'CUSTOMER', 'ACTIVE'),
    (3, 'Customer', 'Two', 'customer2@example.com', '$2a$10$fuU9AS2iO6DIsgblasDaPOmsk8QZ0kQ3YmuKTXzQGj.KsnMS2NYGW', 'CUSTOMER', 'ACTIVE');

INSERT INTO accounts (id, user_id, account_number, account_type, balance, currency, status)
VALUES
    (1, 2, 'ACCGO00000000001', 'CHECKING', 25000.0000, 'MKD', 'ACTIVE'),
    (2, 3, 'ACCGO00000000002', 'CHECKING', 15000.0000, 'MKD', 'ACTIVE'),
    (3, 2, 'ACCGO00000000003', 'SAVINGS', 50000.0000, 'MKD', 'ACTIVE');

INSERT INTO merchants (id, name, category, status)
VALUES
    (1, 'Market One', 'GROCERY', 'ACTIVE'),
    (2, 'Fuel Station', 'FUEL', 'ACTIVE'),
    (3, 'Blocked Shop', 'RETAIL', 'INACTIVE');

INSERT INTO transactions (id, account_id, type, direction, amount, currency, status, reference, description, created_at)
VALUES
    (1, 1, 'DEPOSIT', 'CREDIT', 25000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000201', 'Initial seed deposit', NOW() - INTERVAL '10 days'),
    (2, 2, 'DEPOSIT', 'CREDIT', 15000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000202', 'Initial seed deposit', NOW() - INTERVAL '10 days'),
    (3, 3, 'DEPOSIT', 'CREDIT', 50000.0000, 'MKD', 'SUCCESS', '00000000-0000-0000-0000-000000000203', 'Initial seed deposit', NOW() - INTERVAL '10 days');

SELECT setval('users_id_seq', (SELECT MAX(id) FROM users));
SELECT setval('accounts_id_seq', (SELECT MAX(id) FROM accounts));
SELECT setval('merchants_id_seq', (SELECT MAX(id) FROM merchants));
SELECT setval('transactions_id_seq', (SELECT MAX(id) FROM transactions));
