-- name: CreateTask :one
INSERT INTO tasks (title, description, status, priority, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1;

-- name: ListTasks :many
-- Keyset pagination. The row comparison (created_at, id) < (?, ?) is deliberate:
-- Postgres turns that form into a single index range scan on
-- idx_tasks_created_at_id, whereas the expanded
-- "created_at < ? OR (created_at = ? AND id < ?)" does not optimize as well.
-- A NULL cursor means "first page". id is the tiebreaker that makes the sort a
-- total order -- created_at defaults to now(), which is the *transaction*
-- timestamp, so rows inserted together share it exactly.
SELECT * FROM tasks
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (
    sqlc.narg('cursor_created_at')::timestamptz IS NULL
    OR (created_at, id) < (
         sqlc.narg('cursor_created_at')::timestamptz,
         sqlc.narg('cursor_id')::bigint
       )
  )
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit');

-- name: UpdateTask :one
UPDATE tasks
SET title = $2, description = $3, status = $4,
    priority = $5, due_date = $6, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1;