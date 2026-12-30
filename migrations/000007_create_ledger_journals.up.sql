CREATE TABLE ledger_journals (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    transaction_id BIGINT REFERENCES transactions(id),
    payout_id BIGINT REFERENCES payouts(id),
    event_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CHECK (
        (transaction_id IS NOT NULL AND payout_id IS NULL)
        OR
        (transaction_id IS NULL AND payout_id IS NOT NULL)
    )
);
