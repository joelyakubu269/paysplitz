CREATE TABLE split_rules (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES users(id),
    allocation_type VARCHAR(30) NOT NULL,
    value BIGINT NOT NULL CHECK (value > 0),
    priority INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    wallet_id BIGINT REFERENCES wallets(id),
    beneficiary_id BIGINT REFERENCES beneficiaries(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        (wallet_id IS NOT NULL AND beneficiary_id IS NULL)
        OR
        (wallet_id IS NULL AND beneficiary_id IS NOT NULL)
    )
);
