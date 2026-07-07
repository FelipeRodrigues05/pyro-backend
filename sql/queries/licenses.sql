-- name: CreateLicense :one
-- user_id e organization_id são nullable (sqlc.narg) porque o CHECK
-- da tabela exige exatamente um dos dois preenchido, nunca os dois.
INSERT INTO licenses (plan_id, user_id, organization_id, expires_at)
VALUES ($1, sqlc.narg('user_id'), sqlc.narg('organization_id'), sqlc.narg('expires_at'))
RETURNING *;

-- name: GetLicenseByID :one
SELECT *
FROM licenses
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListLicenses :many
SELECT *
FROM licenses
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: DeleteLicense :exec
UPDATE licenses
SET deleted_at = now(),
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL;
