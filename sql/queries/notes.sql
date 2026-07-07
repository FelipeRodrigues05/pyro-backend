-- name: CreateNote :one
INSERT INTO notes (workspace_id, title, content, tags)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetNoteByID :one
SELECT *
FROM notes
WHERE id = $1
  AND deleted_at IS NULL;

-- name: ListNotes :many
SELECT *
FROM notes
WHERE workspace_id = $1
  AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: DeleteNote :exec
UPDATE notes
SET deleted_at = now(),
    updated_at = now()
WHERE id = $1
  AND deleted_at IS NULL;
