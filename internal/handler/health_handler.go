package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/gixtech/go-boilerplate/pkg/response"
)

// NewHealthHandler registers the health check route.
func NewHealthHandler(r chi.Router) {
	h := &HealthHandler{}
	r.Get("/health", h.HealthCheck)
}

type HealthHandler struct{}

// HealthCheck returns the service status.
// @Summary Health check
// @Description Get the current status of the API service
// @Tags Health
// @Produce json
// @Success 200 {object} response.Envelope "Service is healthy"
// @Router /health [get]
func (h *HealthHandler) HealthCheck(w http.ResponseWriter, r *http.Request) {
	response.Write(w, http.StatusOK, response.WithMessage("OK"), response.WithData(map[string]string{"status": "ok"}))
}
