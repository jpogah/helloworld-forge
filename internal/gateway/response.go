package gateway

import (
	"encoding/json"
	"net/http"

	"github.com/example/helloworld-forge/internal/validate"
)

// respondJSON writes a JSON response with the given status code and payload.
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if payload != nil {
		json.NewEncoder(w).Encode(payload)
	}
}

// respondError writes a JSON error response.
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{"error": message})
}

// respondValidationError writes a 422 response with validation error details.
func respondValidationError(w http.ResponseWriter, errs validate.Errors) {
	respondJSON(w, http.StatusUnprocessableEntity, map[string]interface{}{
		"error":   "validation failed",
		"details": errs,
	})
}
