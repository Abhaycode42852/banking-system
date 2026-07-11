CREATE TABLE transactions (
    transaction_id UUID PRIMARY KEY,

    from_account_id UUID NOT NULL
        REFERENCES accounts(account_id),

    to_account_id UUID NOT NULL
        REFERENCES accounts(account_id),

    amount NUMERIC(15,2) NOT NULL
        CHECK (amount > 0),

    transaction_type VARCHAR(20) NOT NULL
        CHECK (
            transaction_type IN (
                'TRANSFER',
                'DEPOSIT',
                'WITHDRAWAL'
            )
        ),

    transaction_status VARCHAR(20) NOT NULL
        CHECK (
            transaction_status IN (
                'PENDING',
                'COMPLETED',
                'FAILED'
            )
        ),

    failure_reason VARCHAR(255),

    reference VARCHAR(100),

    description TEXT,

    idempotency_key UUID UNIQUE,

    created_at TIMESTAMP NOT NULL,

    updated_at TIMESTAMP NOT NULL
);


CREATE INDEX idx_transactions_from_account_created_at
ON transactions(from_account_id, created_at DESC);

CREATE INDEX idx_transactions_to_account_created_at
ON transactions(to_account_id, created_at DESC);
