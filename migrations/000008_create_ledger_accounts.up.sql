CREATE TABLE ledger_accounts (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT REFERENCES users(id),
    wallet_id BIGINT UNIQUE REFERENCES wallets(id),
    account_code VARCHAR(50) NOT NULL,
    account_type VARCHAR(20) NOT NULL
        CHECK (account_type IN ('asset', 'liability', 'equity', 'income', 'expense')),
    currency VARCHAR(3) NOT NULL DEFAULT 'NGN',
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (wallet_id IS NULL OR user_id IS NOT NULL)
);

CREATE UNIQUE INDEX idx_user_ledger_account_code
ON ledger_accounts (user_id, account_code)
WHERE user_id IS NOT NULL AND wallet_id IS NULL;

CREATE UNIQUE INDEX idx_platform_ledger_account_code
ON ledger_accounts (account_code)
WHERE user_id IS NULL;
