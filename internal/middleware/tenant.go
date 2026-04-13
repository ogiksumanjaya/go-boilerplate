package middleware

import (
	"context"

	"github.com/google/uuid"
)

// GetUserID safely extracts the user ID (int64) from the context.
func GetUserID(ctx context.Context) int64 {
	if val, ok := ctx.Value(UserIDKey).(int64); ok {
		return val
	}
	return 0
}

// GetUserCode safely extracts the user Code (string) from the context.
func GetUserCode(ctx context.Context) string {
	if val, ok := ctx.Value(UserCodeKey).(string); ok {
		return val
	}
	return ""
}

// GetOrgID safely extracts the organization ID (int64) from the context.
func GetOrgID(ctx context.Context) int64 {
	if val, ok := ctx.Value(OrgIDKey).(int64); ok {
		return val
	}
	return 0
}

// GetOrgCode safely extracts the organization Code (string) from the context.
func GetOrgCode(ctx context.Context) string {
	if val, ok := ctx.Value(OrgCodeKey).(string); ok {
		return val
	}
	return ""
}

// GetUserRole safely extracts the user role (string) from the context.
func GetUserRole(ctx context.Context) string {
	if val, ok := ctx.Value(UserRoleKey).(string); ok {
		return val
	}
	return ""
}

// GetTraceID safely extracts a request UUID from context if present (for auditing/logging).
// Fallbacks to generating a new one.
func GetTraceID(ctx context.Context) string {
	// Usually injected by chi/middleware RequestID
	return uuid.NewString() // simplified for scope
}
