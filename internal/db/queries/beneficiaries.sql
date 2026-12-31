-- name: CreateBeneficiary :one
INSERT INTO beneficiaries (
    user_id,
    name,
    bank_code,
    bank_account
)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetBeneficiaryByID :one
SELECT *
FROM beneficiaries
WHERE id = $1
LIMIT 1;

-- name: GetBeneficiariesByUserID :many
SELECT *
FROM beneficiaries
WHERE user_id = $1
ORDER BY created_at DESC;

-- name: UpdateBeneficiary :one
UPDATE beneficiaries
SET
    name = $2,
    bank_code = $3,
    bank_account = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateBeneficiary :exec
UPDATE beneficiaries
SET
    is_active = FALSE,
    updated_at = NOW()
WHERE id = $1;
