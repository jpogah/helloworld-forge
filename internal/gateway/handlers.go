package gateway

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Server holds shared dependencies for all HTTP handlers.
type Server struct {
	Router chi.Router
}

// NewServer creates a new Server and registers all routes.
func NewServer() *Server {
	s := &Server{
		Router: chi.NewRouter(),
	}
	s.registerRoutes()
	return s
}

func (s *Server) registerRoutes() {
	s.Router.Get("/healthz", s.handleHealth)

	s.Router.Route("/v1", func(r chi.Router) {
		r.Route("/apps", func(r chi.Router) {
			r.Get("/", s.handleListApps)
			r.Post("/", s.handleCreateApp)
			r.Get("/{appID}", s.handleGetApp)
		})

		r.Route("/todos", func(r chi.Router) {
			r.Post("/", s.handleCreateTodo)
			r.Get("/", s.handleListTodos)
			r.Get("/{todoID}", s.handleGetTodo)
			r.Patch("/{todoID}", s.handleUpdateTodo)
			r.Delete("/{todoID}", s.handleDeleteTodo)
		})
	})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
