CREATE TABLE accounts (
    account_id UUID PRIMARY KEY,

    name VARCHAR(100) NOT NULL,

    email VARCHAR(255) UNIQUE NOT NULL,

    balance NUMERIC(15,2) NOT NULL CHECK (balance >= 0),

    status VARCHAR(20) NOT NULL 
    CHECK (
        status IN (
            'ACTIVE',
            'INACTIVE',
            'SUSPENDED'
        )
    )
    DEFAULT 'ACTIVE',

    created_at TIMESTAMP NOT NULL,

    updated_at TIMESTAMP NOT NULL

);