package middleware

import (
	"net/http"

	"github.com/rs/zerolog/log"

	"github.com/gixtech/go-boilerplate/pkg/response"
)

// Recovery is an HTTP middleware that recovers from panics,
// logs the error, and returns a 500 JSON response.
func Recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error().
					Interface("panic", err).
					Str("method", r.Method).
					Str("path", r.URL.Path).
					Msg("panic recovered")

				response.Write(w, http.StatusInternalServerError, response.WithError("INTERNAL_ERROR", "An unexpected error occurred"))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
