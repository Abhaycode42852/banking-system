CREATE TABLE audit_logs (

    audit_id UUID PRIMARY KEY,

    account_id UUID
        REFERENCES accounts(account_id),

    action VARCHAR(50) NOT NULL,

    entity_type VARCHAR(50) NOT NULL,

    entity_id UUID,

    details JSONB,

    created_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_audit_account
ON audit_logs(account_id);

CREATE INDEX idx_audit_action
ON audit_logs(action);

CREATE INDEX idx_audit_created_at
ON audit_logs(created_at);