package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/repository"

	"github.com/gixtech/go-boilerplate/pkg/response"
)

type AuditHandler struct {
	auditRepo repository.AuditLogRepository
}

func NewAuditHandler(r chi.Router, auditRepo repository.AuditLogRepository) {
	h := &AuditHandler{
		auditRepo: auditRepo,
	}

	r.Route("/v1/audit-logs", func(r chi.Router) {
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Get("/", h.List)
	})
}

// List retrieves a list of audit logs for the current organization.
// @Summary List audit logs
// @Description Retrieve paginated audit trail for the tenant
// @Tags Audit Logs
// @Security Bearer
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Success 200 {object} response.Envelope{data=dto.PaginatedResponse[entity.AuditLog]} "Audit logs list"
// @Router /v1/audit-logs [get]
func (h *AuditHandler) List(w http.ResponseWriter, r *http.Request) {
	params := dto.ParsePagination(r)
	orgID := middleware.GetOrgID(r.Context())

	logs, total, err := h.auditRepo.ListByRecord(r.Context(), orgID, "", 0, params) // List all for tenant
	if err != nil {
		failError(w, err)
		return
	}

	items, meta := dto.NewPaginated(logs, total, params)
	response.Write(w, http.StatusOK, response.WithMessage("Audit logs fetched"), response.WithData(items), response.WithMeta(meta))
}
