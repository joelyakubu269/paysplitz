CREATE TABLE ledger_entries (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    journal_id BIGINT NOT NULL REFERENCES ledger_journals(id),
    ledger_account_id BIGINT NOT NULL REFERENCES ledger_accounts(id),
    entry_type VARCHAR(10) NOT NULL
        CHECK (entry_type IN ('debit', 'credit')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_entries_journal_id
ON ledger_entries(journal_id);

CREATE INDEX idx_ledger_entries_account_id
ON ledger_entries(ledger_account_id);
