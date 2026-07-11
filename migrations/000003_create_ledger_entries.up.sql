CREATE TABLE ledger_entries (

    entry_id UUID PRIMARY KEY,

    transaction_id UUID NOT NULL
        REFERENCES transactions(transaction_id),

    account_id UUID NOT NULL
        REFERENCES accounts(account_id),

    entry_type VARCHAR(10) NOT NULL
        CHECK (
            entry_type IN (
                'DEBIT',
                'CREDIT'
            )
        ),

    amount NUMERIC(15,2) NOT NULL
        CHECK (amount > 0),

    created_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_ledger_transaction
ON ledger_entries(transaction_id);

CREATE INDEX idx_ledger_account
ON ledger_entries(account_id);

CREATE INDEX idx_ledger_created_at
ON ledger_entries(created_at);