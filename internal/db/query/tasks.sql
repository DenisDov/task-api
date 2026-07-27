-- name: CreateTask :one
INSERT INTO tasks (title, description, status, priority, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetTask :one
SELECT * FROM tasks WHERE id = $1;

-- name: ListTasks :many
SELECT * FROM tasks
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
ORDER BY created_at DESC
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountTasks :one
SELECT count(*) FROM tasks
WHERE (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text);

-- name: UpdateTask :one
UPDATE tasks
SET title = $2, description = $3, status = $4,
    priority = $5, due_date = $6, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteTask :execrows
DELETE FROM tasks WHERE id = $1;