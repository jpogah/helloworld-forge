package models

// User represents an authenticated user.
type User struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}
