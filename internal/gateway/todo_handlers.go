package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/example/helloworld-forge/internal/models"
	"github.com/example/helloworld-forge/internal/validate"
)

// In-memory store for todos. Replace with a real store/database in production.
var todos = map[string]*models.Todo{}

type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	Priority    string `json:"priority,omitempty"`
	ProjectID   string `json:"project_id,omitempty"`
}

type updateTodoRequest struct {
	Title       *string `json:"title,omitempty"`
	Description *string `json:"description,omitempty"`
	Priority    *string `json:"priority,omitempty"`
	Completed   *bool   `json:"completed,omitempty"`
}

// handleCreateTodo handles POST /v1/todos.
// Validates that title is required, parses the JSON body, and sets UserID from
// the authenticated user in the request context.
func (s *Server) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var req createTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var errs validate.Errors
	validate.RequireNonEmpty(&errs, "title", req.Title)
	if req.Priority != "" {
		validate.OneOf(&errs, "priority", req.Priority, []string{"low", "medium", "high"})
	}
	if errs.HasErrors() {
		respondValidationError(w, errs)
		return
	}

	now := time.Now().UTC()
	todo := &models.Todo{
		ID:          uuid.New().String(),
		UserID:      user.ID,
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	todos[todo.ID] = todo

	respondJSON(w, http.StatusCreated, todo)
}

// handleGetTodo handles GET /v1/todos/{todoID}.
// Retrieves a single todo by ID and verifies ownership against the
// authenticated user.
func (s *Server) handleGetTodo(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	todoID := chi.URLParam(r, "todoID")
	if todoID == "" {
		respondError(w, http.StatusBadRequest, "missing todo ID")
		return
	}

	todo, ok := todos[todoID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID != user.ID {
		respondError(w, http.StatusForbidden, "access denied")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// handleListTodos handles GET /v1/todos.
// Supports query parameters: status, priority, project_id, limit, offset.
// Returns only todos belonging to the authenticated user.
func (s *Server) handleListTodos(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	statusFilter := r.URL.Query().Get("status")
	priorityFilter := r.URL.Query().Get("priority")
	_ = r.URL.Query().Get("project_id") // reserved for future filtering

	limit := 50
	offset := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	var result []*models.Todo
	for _, todo := range todos {
		if todo.UserID != user.ID {
			continue
		}
		if statusFilter != "" {
			completed := statusFilter == "completed"
			if todo.Completed != completed {
				continue
			}
		}
		if priorityFilter != "" && todo.Priority != priorityFilter {
			continue
		}
		result = append(result, todo)
	}

	// Apply offset and limit.
	if offset > len(result) {
		offset = len(result)
	}
	result = result[offset:]
	if limit < len(result) {
		result = result[:limit]
	}

	if result == nil {
		result = []*models.Todo{}
	}

	respondJSON(w, http.StatusOK, result)
}

// handleUpdateTodo handles PATCH /v1/todos/{todoID}.
// Applies a partial update from the JSON body and verifies ownership against
// the authenticated user.
func (s *Server) handleUpdateTodo(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	todoID := chi.URLParam(r, "todoID")
	if todoID == "" {
		respondError(w, http.StatusBadRequest, "missing todo ID")
		return
	}

	todo, ok := todos[todoID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID != user.ID {
		respondError(w, http.StatusForbidden, "access denied")
		return
	}

	var req updateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var errs validate.Errors
	if req.Title != nil {
		validate.RequireNonEmpty(&errs, "title", *req.Title)
	}
	if req.Priority != nil && *req.Priority != "" {
		validate.OneOf(&errs, "priority", *req.Priority, []string{"low", "medium", "high"})
	}
	if errs.HasErrors() {
		respondValidationError(w, errs)
		return
	}

	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.Completed != nil {
		todo.Completed = *req.Completed
	}
	todo.UpdatedAt = time.Now().UTC()

	respondJSON(w, http.StatusOK, todo)
}

// handleDeleteTodo handles DELETE /v1/todos/{todoID}.
// Deletes a todo by ID after verifying ownership against the authenticated user.
func (s *Server) handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	todoID := chi.URLParam(r, "todoID")
	if todoID == "" {
		respondError(w, http.StatusBadRequest, "missing todo ID")
		return
	}

	todo, ok := todos[todoID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID != user.ID {
		respondError(w, http.StatusForbidden, "access denied")
		return
	}

	delete(todos, todoID)

	w.WriteHeader(http.StatusNoContent)
}
