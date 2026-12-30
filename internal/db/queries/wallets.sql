-- name: CreateWallet :one
INSERT INTO wallets (user_id, type)
VALUES ($1, $2)
RETURNING *;

-- name: GetWalletByID :one
SELECT *
FROM wallets
WHERE id = $1
LIMIT 1;

-- name: GetWalletsByUserID :many
SELECT *
FROM wallets
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: DeactivateWallet :exec
UPDATE wallets
SET is_active = FALSE,
    updated_at = NOW()
WHERE id = $1;
