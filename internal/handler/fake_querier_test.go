package handler

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/denysdovzhenko/task-api/internal/db/sqlc"
)

// fakeQuerier is a minimal in-memory stand-in for sqlc.Querier, letting handler
// tests run without a live Postgres instance.
type fakeQuerier struct {
	createTask func(ctx context.Context, arg sqlc.CreateTaskParams) (sqlc.Task, error)
	getTask    func(ctx context.Context, id int64) (sqlc.Task, error)
	listTasks  func(ctx context.Context, arg sqlc.ListTasksParams) ([]sqlc.Task, error)
	countTasks func(ctx context.Context, status pgtype.Text) (int64, error)
	updateTask func(ctx context.Context, arg sqlc.UpdateTaskParams) (sqlc.Task, error)
	deleteTask func(ctx context.Context, id int64) (int64, error)
}

func (f *fakeQuerier) CreateTask(ctx context.Context, arg sqlc.CreateTaskParams) (sqlc.Task, error) {
	return f.createTask(ctx, arg)
}

func (f *fakeQuerier) GetTask(ctx context.Context, id int64) (sqlc.Task, error) {
	return f.getTask(ctx, id)
}

func (f *fakeQuerier) ListTasks(ctx context.Context, arg sqlc.ListTasksParams) ([]sqlc.Task, error) {
	return f.listTasks(ctx, arg)
}

func (f *fakeQuerier) CountTasks(ctx context.Context, status pgtype.Text) (int64, error) {
	return f.countTasks(ctx, status)
}

func (f *fakeQuerier) UpdateTask(ctx context.Context, arg sqlc.UpdateTaskParams) (sqlc.Task, error) {
	return f.updateTask(ctx, arg)
}

func (f *fakeQuerier) DeleteTask(ctx context.Context, id int64) (int64, error) {
	return f.deleteTask(ctx, id)
}

var _ sqlc.Querier = (*fakeQuerier)(nil)
