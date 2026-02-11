package gateway

import "github.com/go-chi/chi/v5"

func (s *Server) routes(r chi.Router) {
	r.Route("/v1", func(r chi.Router) {
		r.Use(s.authenticate)

		r.Route("/todos", func(r chi.Router) {
			r.Post("/", s.handleCreateTodo)
			r.Get("/", s.handleListTodos)

			r.Route("/{todoID}", func(r chi.Router) {
				r.Get("/", s.handleGetTodo)
				r.Patch("/", s.handleUpdateTodo)
				r.Delete("/", s.handleDeleteTodo)
			})
		})
	})
}
