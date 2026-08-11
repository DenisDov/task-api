package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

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

// ---- handlers ----

// CreateTask godoc
//
//	@Summary		Create a task
//	@Description	Creates a new task. An empty status defaults to "todo".
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			task	body		taskInput	true	"Task to create"
//	@Success		201		{object}	taskResponse
//	@Failure		400		{object}	errorResponse	"malformed JSON body"
//	@Failure		422		{object}	errorResponse	"validation failed"
//	@Failure		500		{object}	errorResponse
//	@Router			/tasks [post]
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	task, err := h.q.CreateTask(r.Context(), sqlc.CreateTaskParams{
		Title: in.Title, Description: in.Description,
		Status: in.Status, Priority: in.Priority, DueDate: in.DueDate,
	})
	if err != nil {
		h.logger.Error("create task", "err", err)
		writeError(w, http.StatusInternalServerError, "could not create task")
		return
	}
	writeJSON(w, http.StatusCreated, toTaskResponse(task))
}

// GetTask godoc
//
//	@Summary		Fetch a task
//	@Tags			tasks
//	@Produce		json
//	@Param			id	path		int	true	"Task ID"
//	@Success		200	{object}	taskResponse
//	@Failure		400	{object}	errorResponse	"invalid task id"
//	@Failure		404	{object}	errorResponse	"task not found"
//	@Router			/tasks/{id} [get]
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	task, err := h.q.GetTask(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		h.logger.Error("get task", "err", err)
		writeError(w, http.StatusInternalServerError, "could not fetch task")
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

type listTasksResponse struct {
	Tasks      []taskResponse `json:"tasks"`
	Page       int32          `json:"page"`
	PageSize   int32          `json:"page_size"`
	TotalItems int64          `json:"total_items"`
}

// ListTasks godoc
//
//	@Summary		List tasks
//	@Description	Filter by status and paginate with page/page_size. Unparseable numeric
//	@Description	values fall back to their defaults rather than erroring.
//	@Tags			tasks
//	@Produce		json
//	@Param			status		query		string	false	"Filter by exact status"	Enums(todo, in_progress, done)
//	@Param			page		query		int		false	"Page number"				default(1)
//	@Param			page_size	query		int		false	"Page size, clamped to 100"	default(20)
//	@Success		200			{object}	listTasksResponse
//	@Failure		500			{object}	errorResponse
//	@Router			/tasks [get]
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	page := parseIntQuery(r, "page", 1)
	pageSize := parseIntQuery(r, "page_size", 20)
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100 // never let a client ask for unbounded rows
	}

	var status pgtype.Text
	if s := r.URL.Query().Get("status"); s != "" {
		status = pgtype.Text{String: s, Valid: true}
	}

	tasks, err := h.q.ListTasks(r.Context(), sqlc.ListTasksParams{
		Status: status, Limit: pageSize, Offset: (page - 1) * pageSize,
	})
	if err != nil {
		h.logger.Error("list tasks", "err", err)
		writeError(w, http.StatusInternalServerError, "could not list tasks")
		return
	}
	total, err := h.q.CountTasks(r.Context(), status)
	if err != nil {
		h.logger.Error("count tasks", "err", err)
		writeError(w, http.StatusInternalServerError, "could not list tasks")
		return
	}

	items := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, toTaskResponse(t))
	}
	writeJSON(w, http.StatusOK, listTasksResponse{
		Tasks: items, Page: page, PageSize: pageSize, TotalItems: total,
	})
}

// UpdateTask godoc
//
//	@Summary		Replace a task
//	@Description	Full replacement, not a patch — omitted fields reset to their defaults.
//	@Tags			tasks
//	@Accept			json
//	@Produce		json
//	@Param			id		path		int			true	"Task ID"
//	@Param			task	body		taskInput	true	"Replacement task"
//	@Success		200		{object}	taskResponse
//	@Failure		400		{object}	errorResponse	"invalid task id or malformed JSON body"
//	@Failure		404		{object}	errorResponse	"task not found"
//	@Failure		422		{object}	errorResponse	"validation failed"
//	@Router			/tasks/{id} [put]
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	task, err := h.q.UpdateTask(r.Context(), sqlc.UpdateTaskParams{
		ID: id, Title: in.Title, Description: in.Description,
		Status: in.Status, Priority: in.Priority, DueDate: in.DueDate,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			writeError(w, http.StatusNotFound, "task not found")
			return
		}
		h.logger.Error("update task", "err", err)
		writeError(w, http.StatusInternalServerError, "could not update task")
		return
	}
	writeJSON(w, http.StatusOK, toTaskResponse(task))
}

// DeleteTask godoc
//
//	@Summary		Delete a task
//	@Tags			tasks
//	@Param			id	path	int	true	"Task ID"
//	@Success		204	"no content"
//	@Failure		400	{object}	errorResponse	"invalid task id"
//	@Failure		404	{object}	errorResponse	"task not found"
//	@Router			/tasks/{id} [delete]
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid task id")
		return
	}
	rows, err := h.q.DeleteTask(r.Context(), id)
	if err != nil {
		h.logger.Error("delete task", "err", err)
		writeError(w, http.StatusInternalServerError, "could not delete task")
		return
	}
	if rows == 0 {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- helpers ----

func decodeInput(w http.ResponseWriter, r *http.Request) (taskInput, bool) {
	var in taskInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return taskInput{}, false
	}
	in = in.normalized()
	if errs := in.validate(); len(errs) > 0 {
		writeValidationError(w, errs)
		return taskInput{}, false
	}
	return in, true
}

func parseID(r *http.Request) (int64, error) {
	return strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
}

func parseIntQuery(r *http.Request, key string, def int32) int32 {
	v := r.URL.Query().Get(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return int32(n)
}
