CREATE TABLE payouts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    user_id BIGINT NOT NULL REFERENCES users(id),
    transaction_id BIGINT NOT NULL REFERENCES transactions(id),
    amount BIGINT NOT NULL CHECK (amount > 0),
    idempotency_key VARCHAR(255) NOT NULL UNIQUE,
    provider_ref VARCHAR(255) UNIQUE,
    status VARCHAR(30) NOT NULL DEFAULT 'pending',

    wallet_id BIGINT REFERENCES wallets(id),
    beneficiary_id BIGINT REFERENCES beneficiaries(id),

    destination_name VARCHAR(255),
    bank_code VARCHAR(20),
    bank_account VARCHAR(34),

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        (wallet_id IS NOT NULL AND beneficiary_id IS NULL)
        OR
        (wallet_id IS NULL AND beneficiary_id IS NOT NULL)
    ),

    CHECK (
        beneficiary_id IS NULL
        OR (
            destination_name IS NOT NULL
            AND bank_code IS NOT NULL
            AND bank_account IS NOT NULL
        )
    )
);
