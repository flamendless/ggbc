package errs

import (
	"errors"
	"strings"
)

// UserMessage returns a safe, user-facing string for HTTP forms (no stack traces or layer tags).
func UserMessage(err error) string {
	if err == nil {
		return ""
	}
	switch {
	case errors.Is(err, ErrUnauthorized):
		return "Invalid credentials. Please try again."
	case errors.Is(err, ErrAccountLocked):
		return "This account is locked. Contact a church administrator."
	case errors.Is(err, ErrForbidden):
		return "You do not have permission to perform that action."
	case errors.Is(err, ErrNotFound):
		return "The requested item could not be found."
	case errors.Is(err, ErrConflict):
		return "That action could not be completed because of a conflict. Please refresh and try again."
	case errors.Is(err, ErrInternal):
		return "Something went wrong on our side. Please try again later."
	}
	msg := err.Error()
	if idx := strings.Index(msg, ": "); errors.Is(err, ErrInvalidInput) && idx >= 0 {
		return strings.TrimSpace(msg[idx+2:])
	}
	if strings.Contains(msg, "invalid input") {
		if idx := strings.Index(msg, ": "); idx >= 0 {
			return strings.TrimSpace(msg[idx+2:])
		}
		return "Please check your input and try again."
	}
	if strings.HasPrefix(msg, "[") || strings.Contains(strings.ToLower(msg), "sqlite") || strings.Contains(msg, "fts5") {
		return "Something went wrong. Please try again."
	}
	return msg
}