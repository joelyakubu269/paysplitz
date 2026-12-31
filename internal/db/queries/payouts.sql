-- name: CreatePayout :one
INSERT INTO payouts (
    user_id,
    transaction_id,
    amount,
    idempotency_key,
    wallet_id,
    beneficiary_id,
    destination_name,
    bank_code,
    bank_account
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
)
RETURNING *;

-- name: GetPayoutByID :one
SELECT *
FROM payouts
WHERE id = $1
LIMIT 1;

-- name: GetPayoutsByUserID :many
SELECT *
FROM payouts
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdatePayoutStatus :exec
UPDATE payouts
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1;
