package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/denysdovzhenko/task-api/internal/db/sqlc"
)

func testHandler(q *fakeQuerier) *Handler {
	return &Handler{q: q, logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

// testRouter mirrors the /v1/tasks routes wired up in internal/server, so
// handler tests exercise real chi URL-param parsing for {id}.
func testRouter(h *Handler) http.Handler {
	r := chi.NewRouter()
	r.Route("/v1/tasks", func(r chi.Router) {
		r.Post("/", h.CreateTask)
		r.Get("/", h.ListTasks)
		r.Get("/{id}", h.GetTask)
		r.Put("/{id}", h.UpdateTask)
		r.Delete("/{id}", h.DeleteTask)
	})
	return r
}

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder, v any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
}

func TestTaskInputValidate(t *testing.T) {
	cases := []struct {
		name    string
		in      taskInput
		wantErr string // field expected in errs, "" means no errors
	}{
		{"valid", taskInput{Title: "buy milk", Priority: 1}, ""},
		{"empty title", taskInput{Title: "  ", Priority: 1}, "title"},
		{"title too long", taskInput{Title: strings.Repeat("a", 201), Priority: 1}, "title"},
		{"invalid status", taskInput{Title: "x", Status: "bogus", Priority: 1}, "status"},
		{"priority too low", taskInput{Title: "x", Priority: -1}, "priority"},
		{"priority too high", taskInput{Title: "x", Priority: 4}, "priority"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := tc.in.validate()
			if tc.wantErr == "" {
				if len(errs) != 0 {
					t.Errorf("validate() = %v, want no errors", errs)
				}
				return
			}
			if _, ok := errs[tc.wantErr]; !ok {
				t.Errorf("validate() = %v, want error on field %q", errs, tc.wantErr)
			}
		})
	}
}

func TestTaskInputNormalized(t *testing.T) {
	cases := []struct {
		name       string
		in         taskInput
		wantStatus string
	}{
		{"empty status defaults to todo", taskInput{Title: "x"}, "todo"},
		{"explicit status is preserved", taskInput{Title: "x", Status: "done"}, "done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := tc.in.normalized()
			if got.Status != tc.wantStatus {
				t.Errorf("normalized().Status = %q, want %q", got.Status, tc.wantStatus)
			}
		})
	}
}

func TestCreateTask_Success(t *testing.T) {
	q := &fakeQuerier{
		createTask: func(_ context.Context, arg sqlc.CreateTaskParams) (sqlc.Task, error) {
			if arg.Status != "todo" {
				t.Errorf("expected default status 'todo', got %q", arg.Status)
			}
			return sqlc.Task{ID: 1, Title: arg.Title, Status: arg.Status, CreatedAt: time.Now(), UpdatedAt: time.Now()}, nil
		},
	}
	h := testHandler(q)
	body := `{"title":"buy milk","priority":1}`
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks/", strings.NewReader(body))
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	var got taskResponse
	decodeBody(t, rec, &got)
	if got.ID != 1 || got.Status != "todo" {
		t.Errorf("got %+v, want ID=1 Status=todo", got)
	}
}

func TestCreateTask_ValidationError(t *testing.T) {
	h := testHandler(&fakeQuerier{})
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks/", strings.NewReader(`{"title":""}`))
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusUnprocessableEntity, rec.Body.String())
	}
	var got errorResponse
	decodeBody(t, rec, &got)
	if _, ok := got.Fields["title"]; !ok {
		t.Errorf("expected validation error on 'title', got %v", got.Fields)
	}
}

func TestCreateTask_MalformedJSON(t *testing.T) {
	h := testHandler(&fakeQuerier{})
	req := httptest.NewRequest(http.MethodPost, "/v1/tasks/", strings.NewReader(`{not json`))
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestGetTask_Success(t *testing.T) {
	q := &fakeQuerier{
		getTask: func(_ context.Context, id int64) (sqlc.Task, error) {
			return sqlc.Task{ID: id, Title: "buy milk"}, nil
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/42", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	var got taskResponse
	decodeBody(t, rec, &got)
	if got.ID != 42 {
		t.Errorf("got ID=%d, want 42", got.ID)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	q := &fakeQuerier{
		getTask: func(_ context.Context, _ int64) (sqlc.Task, error) {
			return sqlc.Task{}, pgx.ErrNoRows
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/99", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func TestGetTask_InvalidID(t *testing.T) {
	h := testHandler(&fakeQuerier{})
	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/not-a-number", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
}

func TestListTasks_PageSizeClamped(t *testing.T) {
	var gotLimit int32
	q := &fakeQuerier{
		listTasks: func(_ context.Context, arg sqlc.ListTasksParams) ([]sqlc.Task, error) {
			gotLimit = arg.Limit
			return nil, nil
		},
		countTasks: func(_ context.Context, _ pgtype.Text) (int64, error) {
			return 0, nil
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodGet, "/v1/tasks/?page_size=500", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusOK, rec.Body.String())
	}
	if gotLimit != 100 {
		t.Errorf("page_size clamped to %d, want 100", gotLimit)
	}
}

func TestUpdateTask_NotFound(t *testing.T) {
	q := &fakeQuerier{
		updateTask: func(_ context.Context, _ sqlc.UpdateTaskParams) (sqlc.Task, error) {
			return sqlc.Task{}, pgx.ErrNoRows
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodPut, "/v1/tasks/1", strings.NewReader(`{"title":"x"}`))
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}

func TestDeleteTask_Success(t *testing.T) {
	q := &fakeQuerier{
		deleteTask: func(_ context.Context, _ int64) (int64, error) {
			return 1, nil
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodDelete, "/v1/tasks/1", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
}

func TestDeleteTask_NotFound(t *testing.T) {
	q := &fakeQuerier{
		deleteTask: func(_ context.Context, _ int64) (int64, error) {
			return 0, nil
		},
	}
	h := testHandler(q)
	req := httptest.NewRequest(http.MethodDelete, "/v1/tasks/1", nil)
	rec := httptest.NewRecorder()

	testRouter(h).ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
