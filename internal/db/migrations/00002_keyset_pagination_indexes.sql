-- +goose Up
-- +goose StatementBegin
-- Keyset pagination seeks on the row-comparison (created_at, id) < (?, ?), so the
-- index has to carry the id tiebreaker in the same direction as the ORDER BY for
-- Postgres to serve a page as a single index range scan.
CREATE INDEX idx_tasks_created_at_id ON tasks (created_at DESC, id DESC);

-- Same, for the status-filtered variant.
CREATE INDEX idx_tasks_status_created_at_id ON tasks (status, created_at DESC, id DESC);

-- Both old indexes are now redundant prefixes of the composites above.
DROP INDEX idx_tasks_created_at;
DROP INDEX idx_tasks_status;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
CREATE INDEX idx_tasks_status     ON tasks (status);
CREATE INDEX idx_tasks_created_at ON tasks (created_at DESC);

DROP INDEX idx_tasks_status_created_at_id;
DROP INDEX idx_tasks_created_at_id;
-- +goose StatementEnd
