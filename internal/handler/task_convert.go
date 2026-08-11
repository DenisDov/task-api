package handler

import (
	"strings"
	"time"

	"github.com/denysdovzhenko/task-api/internal/db/sqlc"
)

// ---- DTOs: decouple the wire format from the DB model ----

type taskResponse struct {
	ID          int64      `json:"id"`
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    int16      `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func toTaskResponse(t sqlc.Task) taskResponse {
	return taskResponse{
		ID: t.ID, Title: t.Title, Description: t.Description,
		Status: t.Status, Priority: t.Priority, DueDate: t.DueDate,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}

type taskInput struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	Status      string     `json:"status"`
	Priority    int16      `json:"priority"`
	DueDate     *time.Time `json:"due_date"`
}

func (in taskInput) normalized() taskInput {
	if in.Status == "" {
		in.Status = "todo"
	}
	return in
}

func (in taskInput) validate() map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(in.Title) == "" {
		errs["title"] = "title is required"
	} else if len(in.Title) > 200 {
		errs["title"] = "title must be at most 200 characters"
	}
	if in.Status != "" && !validStatus(in.Status) {
		errs["status"] = "status must be one of: todo, in_progress, done"
	}
	if in.Priority < 0 || in.Priority > 3 {
		errs["priority"] = "priority must be between 0 and 3"
	}
	return errs
}

func validStatus(s string) bool {
	switch s {
	case "todo", "in_progress", "done":
		return true
	}
	return false
}

func (in taskInput) toCreateParams() sqlc.CreateTaskParams {
	return sqlc.CreateTaskParams{
		Title: in.Title, Description: in.Description,
		Status: in.Status, Priority: in.Priority, DueDate: in.DueDate,
	}
}

func (in taskInput) toUpdateParams(id int64) sqlc.UpdateTaskParams {
	return sqlc.UpdateTaskParams{
		ID: id, Title: in.Title, Description: in.Description,
		Status: in.Status, Priority: in.Priority, DueDate: in.DueDate,
	}
}
