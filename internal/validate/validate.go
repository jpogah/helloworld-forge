package validate

import (
	"fmt"
	"strings"
)

// Error represents a validation error with a field name and message.
type Error struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (e Error) Error() string {
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// Errors collects multiple validation errors.
type Errors []Error

func (e Errors) Error() string {
	msgs := make([]string, len(e))
	for i, err := range e {
		msgs[i] = err.Error()
	}
	return strings.Join(msgs, "; ")
}

// HasErrors returns true if there are any validation errors.
func (e Errors) HasErrors() bool {
	return len(e) > 0
}

// Add appends a validation error for the given field.
func (e *Errors) Add(field, message string) {
	*e = append(*e, Error{Field: field, Message: message})
}

// RequireNonEmpty checks that a string field is not empty.
func RequireNonEmpty(errs *Errors, field, value string) {
	if strings.TrimSpace(value) == "" {
		errs.Add(field, "must not be empty")
	}
}

// OneOf checks that a string value is one of the allowed values, if non-empty.
func OneOf(errs *Errors, field, value string, allowed []string) {
	if value == "" {
		return
	}
	for _, a := range allowed {
		if value == a {
			return
		}
	}
	errs.Add(field, fmt.Sprintf("must be one of: %s", strings.Join(allowed, ", ")))
}
