package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/usecase"

	"github.com/gixtech/go-boilerplate/pkg/response"
	"github.com/gixtech/go-boilerplate/pkg/validator"
)

type OrganizationHandler struct {
	uc usecase.OrganizationUseCase
	v  *validator.Validator
}

func NewOrganizationHandler(r chi.Router, uc usecase.OrganizationUseCase, v *validator.Validator) {
	h := &OrganizationHandler{
		uc: uc,
		v:  v,
	}

	r.Route("/v1/organizations", func(r chi.Router) {
		r.With(middleware.RequireRole(entity.RoleSuperAdmin)).Post("/", h.Create)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin)).Get("/", h.List)

		r.Get("/{code}", h.GetByCode)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Put("/{code}", h.Update)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin)).Delete("/{code}", h.Delete)
	})
}

// Create creates a new organization (SuperAdmin only).
// @Summary Create organization
// @Description Register a new tenant organization in the system
// @Tags Organizations
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body dto.CreateOrganizationRequest true "Organization details"
// @Success 201 {object} response.Envelope{data=dto.OrganizationResponse} "Organization created"
// @Router /v1/organizations [post]
func (h *OrganizationHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateOrganizationRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	org, err := h.uc.Create(r.Context(), req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusCreated, response.WithMessage("Organization created"), response.WithData(org))
}

// List retrieves a paginated list of all organizations (SuperAdmin only).
// @Summary List organizations
// @Description Retrieve all organizations with pagination and search
// @Tags Organizations
// @Security Bearer
// @Produce json
// @Param page query int false "Page number"
// @Param limit query int false "Items per page"
// @Param search query string false "Search by name"
// @Success 200 {object} response.Envelope{data=dto.PaginatedResponse[dto.OrganizationResponse]} "Organization list"
// @Router /v1/organizations [get]
func (h *OrganizationHandler) List(w http.ResponseWriter, r *http.Request) {
	params := dto.ParsePagination(r)

	res, meta, err := h.uc.List(r.Context(), params)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Organizations fetched"), response.WithData(res), response.WithMeta(meta))
}

// GetByCode retrieves a specific organization details.
// @Summary Get organization
// @Description Get specific organization details by its public code
// @Tags Organizations
// @Security Bearer
// @Produce json
// @Param code path string true "Organization Public Code"
// @Success 200 {object} response.Envelope{data=dto.OrganizationResponse} "Organization data"
// @Router /v1/organizations/{code} [get]
func (h *OrganizationHandler) GetByCode(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	// Tenancy enforcement: Admin PT / Employee can only see their own org.
	reqOrgCode := middleware.GetOrgCode(r.Context())
	if middleware.GetUserRole(r.Context()) != string(entity.RoleSuperAdmin) && reqOrgCode != code {
		failError(w, entity.ErrOrgNotFound)
		return
	}

	org, err := h.uc.GetByCode(r.Context(), code)
	if err != nil {
		failError(w, err)
		return
	}

	res := dto.OrganizationResponse{
		Code:      org.Code,
		Name:      org.Name,
		Address:   org.Address,
		Phone:     org.Phone,
		Email:     org.Email,
		LogoURL:   org.LogoURL,
		IsActive:  org.IsActive,
		CreatedAt: org.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	response.Write(w, http.StatusOK, response.WithMessage("Organization fetched"), response.WithData(res))
}

// Update updates organization details.
// @Summary Update organization
// @Description Update name, address, or status for a specific organization
// @Tags Organizations
// @Security Bearer
// @Accept json
// @Produce json
// @Param code path string true "Organization Public Code"
// @Param request body dto.UpdateOrganizationRequest true "Update details"
// @Success 200 {object} response.Envelope{data=dto.OrganizationResponse} "Updated organization"
// @Router /v1/organizations/{code} [put]
func (h *OrganizationHandler) Update(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	// Tenancy enforcement
	reqOrgCode := middleware.GetOrgCode(r.Context())
	if middleware.GetUserRole(r.Context()) != string(entity.RoleSuperAdmin) && reqOrgCode != code {
		failError(w, entity.ErrForbidden)
		return
	}

	var req dto.UpdateOrganizationRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	org, err := h.uc.Update(r.Context(), code, req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Organization updated"), response.WithData(org))
}

// Delete removes an organization (SuperAdmin only).
// @Summary Delete organization
// @Description Soft-delete an organization and deactivate its users
// @Tags Organizations
// @Security Bearer
// @Produce json
// @Param code path string true "Organization Public Code"
// @Success 200 {object} response.Envelope "Organization deleted"
// @Router /v1/organizations/{code} [delete]
func (h *OrganizationHandler) Delete(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	err := h.uc.Delete(r.Context(), code)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Organization deleted"))
}
