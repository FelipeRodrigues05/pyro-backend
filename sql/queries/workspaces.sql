-- name: CreateWorkspace :one
-- user_id e organization_id são nullable (sqlc.narg) porque o CHECK
-- da tabela exige exatamente um dos dois preenchido, nunca os dois.
INSERT INTO workspaces (name, user_id, organization_id)
VALUES ($1, sqlc.narg('user_id'), sqlc.narg('organization_id'))
RETURNING *;

-- name: GetWorkspaceByID :one
SELECT *
FROM workspaces
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListWorkspaces :many
-- lista apenas workspaces do usuário ou da organização informados,
-- nunca a tabela inteira, pra não vazar workspace entre tenants
SELECT *
FROM workspaces
WHERE deleted_at IS NULL
  AND (user_id = sqlc.narg('user_id') OR organization_id = sqlc.narg('organization_id'))
ORDER BY created_at DESC;

-- name: DeleteWorkspace :exec
UPDATE workspaces
SET deleted_at = now(),
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL;
