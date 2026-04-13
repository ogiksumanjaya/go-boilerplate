package middleware

import (
	"net/http"

	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/pkg/response"
)

// RequireRole restricts handler access to users holding at least one of the permitted roles.
func RequireRole(roles ...entity.UserRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			currentRole := GetUserRole(r.Context())
			if currentRole == "" {
				response.Write(w, http.StatusUnauthorized, response.WithError("UNAUTHORIZED", "User identity not established"))
				return
			}

			for _, role := range roles {
				if currentRole == string(role) {
					next.ServeHTTP(w, r)
					return
				}
			}

			response.Write(w, http.StatusForbidden, response.WithError("FORBIDDEN", "Insufficient privileges for this operation"))
		})
	}
}
