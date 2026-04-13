package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gixtech/go-boilerplate/pkg/response"
	"github.com/gixtech/go-boilerplate/pkg/token"
)

type contextKey string

// Context payload keys
const (
	UserIDKey   contextKey = "user_id"
	UserCodeKey contextKey = "user_code"
	OrgIDKey    contextKey = "org_id"
	OrgCodeKey  contextKey = "org_code"
	UserRoleKey contextKey = "user_role"
)

// Auth returns a middleware that validates JWT Bearer tokens
// and injects tenancy identifiers into the request context.
func Auth(tokenSvc *token.JWT) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				response.Write(w, http.StatusUnauthorized, response.WithError("MISSING_TOKEN", "Authorization token required"))
				return
			}

			// Strip "Bearer " prefix if present (Swagger may send raw token)
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			tokenStr = strings.TrimSpace(tokenStr)

			claims, err := tokenSvc.ValidateAccessToken(tokenStr)
			if err != nil {
				response.Write(w, http.StatusUnauthorized, response.WithError("INVALID_TOKEN", "Invalid or expired token"))
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
			ctx = context.WithValue(ctx, UserCodeKey, claims.UserCode)
			ctx = context.WithValue(ctx, OrgIDKey, claims.OrgID)
			ctx = context.WithValue(ctx, OrgCodeKey, claims.OrgCode)
			ctx = context.WithValue(ctx, UserRoleKey, claims.Role)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
