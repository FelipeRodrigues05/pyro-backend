-- name: CreatePlan :one
INSERT INTO plans (name, price)
VALUES ($1, $2)
RETURNING *;

-- name: GetPlanByID :one
SELECT *
FROM plans
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListPlans :many
SELECT *
FROM plans
WHERE deleted_at IS NULL
ORDER BY created_at DESC;

-- name: DeletePlan :exec
UPDATE plans
SET deleted_at = now(),
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL;
