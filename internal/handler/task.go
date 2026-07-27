package handler

import (
	"encoding/base64"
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

func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	in, ok := decodeInput(w, r)
	if !ok {
		return
	}
	status := in.Status
	if status == "" {
		status = "todo"
	}
	task, err := h.q.CreateTask(r.Context(), sqlc.CreateTaskParams{
		Title: in.Title, Description: in.Description,
		Status: status, Priority: in.Priority, DueDate: in.DueDate,
	})
	if err != nil {
		h.logger.Error("create task", "err", err)
		writeError(w, http.StatusInternalServerError, "could not create task")
		return
	}
	writeJSON(w, http.StatusCreated, toTaskResponse(task))
}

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
	Tasks []taskResponse `json:"tasks"`
	Limit int32          `json:"limit"`
	// Absent on the last page. Feed it back as ?cursor= to get the next one.
	NextCursor *string `json:"next_cursor"`
}

func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	limit := parseIntQuery(r, "limit", 20)
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100 // never let a client ask for unbounded rows
	}

	params := sqlc.ListTasksParams{
		// One row past the page: its presence is what tells us there is a next
		// page, so we never hand back a cursor that leads to an empty response.
		Limit: limit + 1,
	}
	if s := r.URL.Query().Get("status"); s != "" {
		params.Status = pgtype.Text{String: s, Valid: true}
	}
	// Unlike limit, a bad cursor can't degrade to a default: silently restarting
	// at the first page would misreport the client's position in the list.
	if raw := r.URL.Query().Get("cursor"); raw != "" {
		c, err := decodeCursor(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid cursor")
			return
		}
		params.CursorCreatedAt = &c.CreatedAt
		params.CursorID = pgtype.Int8{Int64: c.ID, Valid: true}
	}

	tasks, err := h.q.ListTasks(r.Context(), params)
	if err != nil {
		h.logger.Error("list tasks", "err", err)
		writeError(w, http.StatusInternalServerError, "could not list tasks")
		return
	}

	var next *string
	if int32(len(tasks)) > limit {
		tasks = tasks[:limit]
		last := tasks[len(tasks)-1]
		token := encodeCursor(cursor{CreatedAt: last.CreatedAt, ID: last.ID})
		next = &token
	}

	items := make([]taskResponse, 0, len(tasks))
	for _, t := range tasks {
		items = append(items, toTaskResponse(t))
	}
	writeJSON(w, http.StatusOK, listTasksResponse{
		Tasks: items, Limit: limit, NextCursor: next,
	})
}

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
	status := in.Status
	if status == "" {
		status = "todo"
	}
	task, err := h.q.UpdateTask(r.Context(), sqlc.UpdateTaskParams{
		ID: id, Title: in.Title, Description: in.Description,
		Status: status, Priority: in.Priority, DueDate: in.DueDate,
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
	if errs := in.validate(); len(errs) > 0 {
		writeValidationError(w, errs)
		return taskInput{}, false
	}
	return in, true
}

// cursor points at the last row the client has already seen; the next page seeks
// strictly past it. The wire form is opaque base64 on purpose -- clients must not
// build one by hand, so the encoding stays free to change.
type cursor struct {
	CreatedAt time.Time
	ID        int64
}

func encodeCursor(c cursor) string {
	raw := strconv.FormatInt(c.CreatedAt.UnixNano(), 10) + "." + strconv.FormatInt(c.ID, 10)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

func decodeCursor(s string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, err
	}
	tsPart, idPart, ok := strings.Cut(string(raw), ".")
	if !ok {
		return cursor{}, errors.New("cursor missing separator")
	}
	nanos, err := strconv.ParseInt(tsPart, 10, 64)
	if err != nil {
		return cursor{}, err
	}
	id, err := strconv.ParseInt(idPart, 10, 64)
	if err != nil {
		return cursor{}, err
	}
	return cursor{CreatedAt: time.Unix(0, nanos).UTC(), ID: id}, nil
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
