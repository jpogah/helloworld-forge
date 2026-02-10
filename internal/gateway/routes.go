package gateway

import (
	"net/http"
)

func (s *Server) routes() {
	// Static frontend: serve the TODO app from web/todo/
	// These routes are outside the API group and do not require authentication.
	todoFS := http.FileServer(http.Dir("web/todo/"))
	s.router.Handle("/todo/", http.StripPrefix("/todo/", todoFS))
	s.router.HandleFunc("/todo", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/todo/", http.StatusMovedPermanently)
	})

	// API route group (authentication middleware would be applied here)
	s.router.HandleFunc("/api/", s.handleAPI)
}

func (s *Server) handleAPI(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status":"ok"}`))
}
