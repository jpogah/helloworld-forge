package gateway

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/example/helloworld-forge/internal/model"
	"github.com/example/helloworld-forge/internal/store"
	"github.com/example/helloworld-forge/internal/validate"
)

var validPriorities = []string{"low", "medium", "high"}

type createTodoRequest struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
}

type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
	Priority    *string `json:"priority"`
	DueDate     *string `json:"due_date"`
}

// handleCreateTodo creates a new to-do item for the authenticated user.
// POST /v1/todos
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
	validate.OneOf(&errs, "priority", req.Priority, validPriorities)
	if errs.HasErrors() {
		respondValidationError(w, errs)
		return
	}

	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	now := time.Now().UTC()
	todo := &model.Todo{
		ID:          uuid.New(),
		UserID:      uuid.MustParse(user.ID),
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Priority:    priority,
		Done:        false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if req.DueDate != nil {
		t, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid due_date format, expected RFC3339")
			return
		}
		todo.DueDate = &t
	}

	if err := s.Store.CreateTodo(r.Context(), todo); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create todo")
		return
	}

	respondJSON(w, http.StatusCreated, todo)
}

// handleGetTodo returns a single to-do item by ID.
// GET /v1/todos/{todoID}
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

	todo, err := s.Store.GetTodo(r.Context(), todoID)
	if err != nil {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID.String() != user.ID {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// handleListTodos returns to-do items for the authenticated user.
// GET /v1/todos?offset=0&limit=50
func (s *Server) handleListTodos(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	q := r.URL.Query()

	offset := 0
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			respondError(w, http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}
		offset = n
	}

	limit := 50
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			respondError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = n
	}

	result, err := s.Store.ListTodos(r.Context(), store.ListTodosFilter{
		UserID: user.ID,
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		respondError(w, http.StatusInternalServerError, "failed to list todos")
		return
	}

	w.Header().Set("X-Total-Count", strconv.Itoa(result.Total))
	respondJSON(w, http.StatusOK, result.Todos)
}

// handleUpdateTodo updates an existing to-do item.
// PUT /v1/todos/{todoID}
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

	todo, err := s.Store.GetTodo(r.Context(), todoID)
	if err != nil {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID.String() != user.ID {
		respondError(w, http.StatusNotFound, "todo not found")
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
	if req.Priority != nil {
		validate.OneOf(&errs, "priority", *req.Priority, validPriorities)
	}
	if errs.HasErrors() {
		respondValidationError(w, errs)
		return
	}

	if req.Title != nil {
		todo.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		todo.Description = strings.TrimSpace(*req.Description)
	}
	if req.Done != nil {
		todo.Done = *req.Done
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.DueDate != nil {
		t, err := time.Parse(time.RFC3339, *req.DueDate)
		if err != nil {
			respondError(w, http.StatusBadRequest, "invalid due_date format, expected RFC3339")
			return
		}
		todo.DueDate = &t
	}
	todo.UpdatedAt = time.Now().UTC()

	if err := s.Store.UpdateTodo(r.Context(), todo); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to update todo")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// handleDeleteTodo deletes a to-do item by ID.
// DELETE /v1/todos/{todoID}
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

	todo, err := s.Store.GetTodo(r.Context(), todoID)
	if err != nil {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if todo.UserID.String() != user.ID {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if err := s.Store.DeleteTodo(r.Context(), todoID); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to delete todo")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
