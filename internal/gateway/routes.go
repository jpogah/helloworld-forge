package gateway

import "github.com/go-chi/chi/v5"

func (g *Gateway) registerRoutes(r chi.Router) {
	r.Route("/api/v1", func(r chi.Router) {
		// Authenticated routes
		r.Group(func(r chi.Router) {
			r.Use(g.authRequired)

			r.Route("/apps", func(r chi.Router) {
				r.Post("/", g.handleCreateApp)
				r.Get("/", g.handleListApps)
				r.Get("/{appID}", g.handleGetApp)
				r.Put("/{appID}", g.handleUpdateApp)
				r.Delete("/{appID}", g.handleDeleteApp)
			})

			r.Route("/todos", func(r chi.Router) {
				r.Post("/", g.handleCreateTodo)
				r.Get("/", g.handleListTodos)
				r.Get("/{todoID}", g.handleGetTodo)
				r.Put("/{todoID}", g.handleUpdateTodo)
				r.Delete("/{todoID}", g.handleDeleteTodo)
			})
		})
	})
}
