package gateway

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/example/helloworld-forge/internal/validate"
)

type createAppRequest struct {
	Name string `json:"name"`
}

type app struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	UserID string `json:"user_id"`
}

func (s *Server) handleCreateApp(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	var req createAppRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	var errs validate.Errors
	validate.RequireNonEmpty(&errs, "name", req.Name)
	if errs.HasErrors() {
		respondValidationError(w, errs)
		return
	}

	a := app{ID: "app_1", Name: req.Name, UserID: user.ID}
	respondJSON(w, http.StatusCreated, a)
}

func (s *Server) handleListApps(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	respondJSON(w, http.StatusOK, []app{})
}

func (s *Server) handleGetApp(w http.ResponseWriter, r *http.Request) {
	user := UserFromContext(r)
	if user == nil {
		respondError(w, http.StatusUnauthorized, "authentication required")
		return
	}

	appID := chi.URLParam(r, "appID")
	if appID == "" {
		respondError(w, http.StatusBadRequest, "missing app ID")
		return
	}

	respondError(w, http.StatusNotFound, "app not found")
}
