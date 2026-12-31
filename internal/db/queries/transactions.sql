-- name: CreateTransaction :one
INSERT INTO transactions (
    user_id,
    provider_ref,
    amount_received
)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetTransactionByID :one
SELECT *
FROM transactions
WHERE id = $1
LIMIT 1;

-- name: GetTransactionsByUserID :many
SELECT *
FROM transactions
WHERE user_id = $1
ORDER BY created_at DESC;
