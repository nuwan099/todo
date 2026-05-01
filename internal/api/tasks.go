// Package api provides HTTP handlers for the todo REST API.
// All handlers delegate to internal/domain and internal/store — no domain logic lives here.
package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/simple-demo-app-for-bmad/todo/internal/domain"
	"github.com/simple-demo-app-for-bmad/todo/internal/store"
	"github.com/simple-demo-app-for-bmad/todo/internal/timezone"
)

// Handler holds shared dependencies for the REST handlers.
type Handler struct {
	storePath string
}

// NewHandler constructs a Handler for the given task store path.
func NewHandler(storePath string) *Handler {
	return &Handler{storePath: storePath}
}

// taskResponse is the JSON shape returned by all task endpoints.
// is_overdue is computed server-side so the frontend never needs to re-implement the rule.
type taskResponse struct {
	ID          string `json:"id"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	CompleteBy  string `json:"complete_by,omitempty"`
	IsCompleted bool   `json:"is_completed"`
	IsOverdue   bool   `json:"is_overdue"`
}

// toResponse converts a domain.Task to the API response shape.
// Times are formatted as RFC 3339 in IST (Asia/Kolkata).
func toResponse(t domain.Task) taskResponse {
	ist := timezone.IST()
	r := taskResponse{
		ID:          t.ID,
		Description: t.Description,
		CreatedAt:   t.CreatedAt.In(ist).Format(time.RFC3339),
		IsCompleted: t.IsCompleted,
		IsOverdue:   domain.IsOverdue(t, time.Now()),
	}
	if !t.CompleteBy.IsZero() {
		r.CompleteBy = t.CompleteBy.In(ist).Format(time.RFC3339)
	}
	return r
}

// writeJSON sets Content-Type, writes the HTTP status, and serialises v as JSON.
// Content-Type is set here so 204 No Content responses (which bypass writeJSON) never
// receive a spurious application/json header.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error body {"error":"..."} with the given status.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// Health handles GET /health — liveness check.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// ListTasks handles GET /api/tasks[?filter=all|incomplete|completed|overdue].
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks, err := store.Load(h.storePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	filter := r.URL.Query().Get("filter")
	var filtered []domain.Task
	switch filter {
	case "", "incomplete":
		filtered = domain.IncompleteTasks(tasks)
	case "completed":
		filtered = domain.CompletedTasks(tasks)
	case "overdue":
		filtered = domain.OverdueIncompleteTasks(tasks, time.Now())
	case "all":
		filtered = domain.AllTasksSorted(tasks)
	default:
		writeError(w, http.StatusBadRequest, "unknown filter value: use all, incomplete, completed, or overdue")
		return
	}

	out := make([]taskResponse, len(filtered))
	for i, t := range filtered {
		out[i] = toResponse(t)
	}
	writeJSON(w, http.StatusOK, out)
}

// createTaskRequest is the JSON body for POST /api/tasks.
type createTaskRequest struct {
	Description string `json:"description"`
	CompleteBy  string `json:"complete_by"`
}

// CreateTask handles POST /api/tasks.
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: "+err.Error())
		return
	}

	if req.CompleteBy == "" {
		writeError(w, http.StatusBadRequest, "complete_by is required")
		return
	}
	completeBy, err := time.Parse(time.RFC3339, req.CompleteBy)
	if err != nil {
		writeError(w, http.StatusBadRequest, "complete_by must be RFC 3339 (e.g. 2026-05-01T17:00:00+05:30)")
		return
	}

	tasks, err := store.Load(h.storePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	task, err := domain.NewTask(domain.NewIDGenerator(), req.Description, completeBy, time.Now(), tasks)
	if err != nil {
		if errors.Is(err, domain.ErrEmptyDescription) || errors.Is(err, domain.ErrZeroCompleteBy) {
			writeError(w, http.StatusBadRequest, err.Error())
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	tasks = append(tasks, task)
	if err := store.Save(h.storePath, tasks); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, toResponse(task))
}

// CompleteTask handles PATCH /api/tasks/{id}/complete.
func (h *Handler) CompleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tasks, err := store.Load(h.storePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	idx := findTaskIndex(tasks, id)
	if idx < 0 {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}

	tasks[idx] = domain.Complete(tasks[idx])
	if err := store.Save(h.storePath, tasks); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toResponse(tasks[idx]))
}

// UncompleteTask handles PATCH /api/tasks/{id}/uncomplete.
func (h *Handler) UncompleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tasks, err := store.Load(h.storePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	idx := findTaskIndex(tasks, id)
	if idx < 0 {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}

	tasks[idx] = domain.Uncomplete(tasks[idx])
	if err := store.Save(h.storePath, tasks); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, toResponse(tasks[idx]))
}

// DeleteTask handles DELETE /api/tasks/{id}.
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	tasks, err := store.Load(h.storePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	updated, err := domain.RemoveTaskByID(tasks, id)
	if err != nil {
		if errors.Is(err, domain.ErrTaskNotFound) {
			writeError(w, http.StatusNotFound, "task not found")
		} else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	if err := store.Save(h.storePath, updated); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// purgeRequest is the JSON body required for DELETE /api/tasks.
type purgeRequest struct {
	Confirm string `json:"confirm"`
}

// PurgeTasks handles DELETE /api/tasks — purges all tasks when the confirm token is correct.
func (h *Handler) PurgeTasks(w http.ResponseWriter, r *http.Request) {
	var req purgeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, `request body must be JSON: {"confirm":"purge-all"}`)
		return
	}
	if req.Confirm != "purge-all" {
		writeError(w, http.StatusBadRequest, `confirmation required: send {"confirm":"purge-all"} to confirm deletion of all tasks`)
		return
	}

	if err := store.Save(h.storePath, []domain.Task{}); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// findTaskIndex returns the index of the task with the given id, or -1 if not found.
func findTaskIndex(tasks []domain.Task, id string) int {
	for i, t := range tasks {
		if t.ID == id {
			return i
		}
	}
	return -1
}
