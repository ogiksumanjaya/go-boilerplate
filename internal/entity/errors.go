package entity

import "errors"

// Domain-level sentinel errors.
// These are mapped to HTTP status codes in pkg/apierror.
var (
	ErrUserNotFound        = errors.New("user not found")
	ErrOrgNotFound         = errors.New("organization not found")
	ErrEmailAlreadyTaken   = errors.New("email already taken")
	ErrOrgCodeTaken        = errors.New("organization code already taken")
	ErrInvalidCredential   = errors.New("invalid credential")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrUserInactive        = errors.New("user is inactive")
	ErrForcePasswordChange = errors.New("user must change password")
	ErrInvalidResetToken   = errors.New("invalid or expired reset token")
	ErrTokenExpired        = errors.New("token expired")
	ErrInvalidCode         = errors.New("invalid code format")
)
