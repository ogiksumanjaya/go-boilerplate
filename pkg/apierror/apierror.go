package apierror

import (
	"errors"
	"net/http"

	"github.com/gixtech/go-boilerplate/internal/entity"
)

// AppError represents an application-level error with HTTP context.
type AppError struct {
	HTTPStatus int
	Code       string
	Message    string
	Err        error
}

func (e *AppError) Error() string { return e.Message }
func (e *AppError) Unwrap() error { return e.Err }

// MapDomainError translates entity-level errors to HTTP status codes and error codes.
func MapDomainError(err error) (int, string, string) {
	switch {
	case errors.Is(err, entity.ErrUserNotFound):
		return http.StatusNotFound, "USER_NOT_FOUND", "User not found"
	case errors.Is(err, entity.ErrEmailAlreadyTaken):
		return http.StatusConflict, "EMAIL_TAKEN", "Email already registered"
	case errors.Is(err, entity.ErrInvalidCredential):
		return http.StatusUnauthorized, "INVALID_CREDENTIAL", "Invalid email or password"
	case errors.Is(err, entity.ErrUnauthorized):
		return http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"
	case errors.Is(err, entity.ErrForbidden):
		return http.StatusForbidden, "FORBIDDEN", "Access denied"
	default:
		return http.StatusInternalServerError, "INTERNAL_ERROR", "An unexpected error occurred"
	}
}
