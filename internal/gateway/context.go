package gateway

import (
	"context"
	"net/http"

	"github.com/example/helloworld-forge/internal/models"
)

type contextKey string

const userContextKey contextKey = "authenticated_user"

// WithUser stores the authenticated user in the request context.
func WithUser(ctx context.Context, user *models.User) context.Context {
	return context.WithValue(ctx, userContextKey, user)
}

// UserFromContext extracts the authenticated user from the request context.
// Returns nil if no user is present.
func UserFromContext(r *http.Request) *models.User {
	user, _ := r.Context().Value(userContextKey).(*models.User)
	return user
}
