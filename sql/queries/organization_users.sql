-- Tabela de junção (sem id/deleted_at próprios), então o CRUD aqui é
-- adaptado: "criar" é adicionar o membro, "ler" é listar membros/orgs,
-- "deletar" é remover a associação de verdade (hard delete, não tem
-- deleted_at nessa tabela).

-- name: AddOrganizationMember :one
INSERT INTO organization_users (organization_id, user_id)
VALUES ($1, $2)
RETURNING *;

-- name: ListOrganizationMembers :many
SELECT u.*
FROM users u
JOIN organization_users ou ON ou.user_id = u.id
WHERE ou.organization_id = $1
  AND u.deleted_at IS NULL
ORDER BY u.name;

-- name: ListUserOrganizations :many
SELECT o.*
FROM organizations o
JOIN organization_users ou ON ou.organization_id = o.id
WHERE ou.user_id = $1
  AND o.deleted_at IS NULL
ORDER BY o.name;

-- name: RemoveOrganizationMember :exec
DELETE FROM organization_users
WHERE organization_id = $1
  AND user_id = $2;
