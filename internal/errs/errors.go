package errs

import "errors"

var (
	ErrNotFound      = errors.New("[SERVICE] not found")
	ErrUnauthorized  = errors.New("[AUTH] unauthorized")
	ErrForbidden     = errors.New("[AUTH] forbidden")
	ErrInvalidInput  = errors.New("[SERVICE] invalid input")
	ErrConflict      = errors.New("[SERVICE] conflict")
	ErrInternal      = errors.New("[SERVER] internal error")
	ErrAccountLocked = errors.New("[AUTH] account locked")
)
