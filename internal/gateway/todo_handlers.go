package gateway

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/example/helloworld-forge/internal/models"
	"github.com/example/helloworld-forge/internal/validate"
)

var validPriorities = []string{"low", "medium", "high"}

// In-memory store keyed by userID -> todoID -> Todo.
var todoStore = map[string]map[string]*models.Todo{}

type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Priority    string `json:"priority"`
}

type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Priority    *string `json:"priority"`
	Completed   *bool   `json:"completed"`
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

	now := time.Now().UTC()
	priority := req.Priority
	if priority == "" {
		priority = "medium"
	}

	todo := &models.Todo{
		ID:          uuid.New().String(),
		UserID:      user.ID,
		Title:       strings.TrimSpace(req.Title),
		Description: strings.TrimSpace(req.Description),
		Priority:    priority,
		Completed:   false,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if todoStore[user.ID] == nil {
		todoStore[user.ID] = map[string]*models.Todo{}
	}
	todoStore[user.ID][todo.ID] = todo

	respondJSON(w, http.StatusCreated, todo)
}

// handleListTodos returns to-do items for the authenticated user.
// GET /v1/todos?completed=true&priority=high&limit=20&offset=0
func (s *Server) handleListTodos(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	q := r.URL.Query()

	// Parse optional filters.
	var filterCompleted *bool
	if v := q.Get("completed"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			respondError(w, http.StatusBadRequest, fmt.Sprintf("invalid completed value: %q", v))
			return
		}
		filterCompleted = &b
	}

	filterPriority := q.Get("priority")
	if filterPriority != "" {
		var errs validate.Errors
		validate.OneOf(&errs, "priority", filterPriority, validPriorities)
		if errs.HasErrors() {
			respondValidationError(w, errs)
			return
		}
	}

	limit := 20
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 {
			respondError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = n
	}

	offset := 0
	if v := q.Get("offset"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			respondError(w, http.StatusBadRequest, "offset must be a non-negative integer")
			return
		}
		offset = n
	}

	// Collect matching todos.
	userTodos := todoStore[user.ID]
	var results []models.Todo
	for _, todo := range userTodos {
		if filterCompleted != nil && todo.Completed != *filterCompleted {
			continue
		}
		if filterPriority != "" && todo.Priority != filterPriority {
			continue
		}
		results = append(results, *todo)
	}

	// Apply offset and limit.
	total := len(results)
	if offset > total {
		offset = total
	}
	end := offset + limit
	if end > total {
		end = total
	}
	page := results[offset:end]

	// Ensure a JSON array (not null) when empty.
	if page == nil {
		page = []models.Todo{}
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"todos":  page,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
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

	todo, ok := todoStore[user.ID][todoID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	respondJSON(w, http.StatusOK, todo)
}

// handleUpdateTodo partially updates a to-do item.
// PATCH /v1/todos/{todoID}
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

	todo, ok := todoStore[user.ID][todoID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	var req updateTodoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate provided fields.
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

	// Apply partial updates.
	if req.Title != nil {
		todo.Title = strings.TrimSpace(*req.Title)
	}
	if req.Description != nil {
		todo.Description = strings.TrimSpace(*req.Description)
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

	userTodos, ok := todoStore[user.ID]
	if !ok {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	if _, exists := userTodos[todoID]; !exists {
		respondError(w, http.StatusNotFound, "todo not found")
		return
	}

	delete(userTodos, todoID)

	w.WriteHeader(http.StatusNoContent)
}
