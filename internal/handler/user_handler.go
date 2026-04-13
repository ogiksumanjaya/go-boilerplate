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

type UserHandler struct {
	uc usecase.UserUseCase
	v  *validator.Validator
}

func NewUserHandler(r chi.Router, uc usecase.UserUseCase, v *validator.Validator) {
	h := &UserHandler{
		uc: uc,
		v:  v,
	}

	r.Route("/v1/users", func(r chi.Router) {
		r.Get("/me", h.GetProfile)
		r.Put("/me", h.UpdateProfile)
		r.Put("/me/password", h.ChangePassword)

		// Admin endpoints
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Get("/", h.ListUsers)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Post("/", h.CreateUser)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Get("/{code}", h.GetUser)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Put("/{code}", h.UpdateUser)
		r.With(middleware.RequireRole(entity.RoleSuperAdmin, entity.RoleAdmin)).Delete("/{code}", h.DeactivateUser)
	})
}

func (h *UserHandler) getCodeFromCtx(r *http.Request) string {
	return middleware.GetUserCode(r.Context())
}

// GetProfile retrieves the currently authenticated user's profile.
// @Summary Get member profile
// @Description Retrieve details of the current authenticated user
// @Tags Users
// @Security Bearer
// @Produce json
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "Profile Data"
// @Failure 401 {object} response.Envelope "Unauthorized"
// @Router /v1/users/me [get]
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	code := h.getCodeFromCtx(r)
	user, err := h.uc.GetByCode(r.Context(), code)
	if err != nil {
		failError(w, err)
		return
	}

	res := dto.UserResponse{
		Code:                user.Code,
		Name:                user.Name,
		Email:               user.Email,
		Role:                string(user.Role),
		IsActive:            user.IsActive,
		ForcePasswordChange: user.ForcePasswordChange,
		CreatedAt:           user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	response.Write(w, http.StatusOK, response.WithMessage("Profile fetched successfully"), response.WithData(res))
}

// UpdateProfile updates the currently authenticated user's profile.
// @Summary Update member profile
// @Description Update name for the current authenticated user
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body dto.UpdateProfileRequest true "Profile details"
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "Updated Profile"
// @Failure 400 {object} response.Envelope "Validation error"
// @Router /v1/users/me [put]
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	code := h.getCodeFromCtx(r)

	var req dto.UpdateProfileRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	// Maps Profile request to broader user usecase request.
	// Role and IsActive left untouched to avoid privilege escalation.
	uReq := dto.UpdateUserRequest{Name: req.Name}

	user, err := h.uc.UpdateUser(r.Context(), code, uReq)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Profile updated successfully"), response.WithData(dto.UserResponse{Code: user.Code, Name: user.Name, Email: user.Email}))
}

// ChangePassword updates the user's password.
// @Summary Change password
// @Description Change the password for the current authenticated user
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body dto.ChangePasswordRequest true "Old and new password"
// @Success 200 {object} response.Envelope "Password updated"
// @Failure 400 {object} response.Envelope "Invalid password format"
// @Router /v1/users/me/password [put]
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	code := h.getCodeFromCtx(r)

	var req dto.ChangePasswordRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	if err := h.uc.ChangePassword(r.Context(), code, req); err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Password changed successfully"))
}

// -------------------------------------------------------------
// Admin Handlers
// -------------------------------------------------------------

// ListUsers lists users within the same organization.
// @Summary List users
// @Description Retrieve a paginated list of users for the tenant
// @Tags Users
// @Security Bearer
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param search query string false "Search by name or email"
// @Success 200 {object} response.Envelope{data=dto.PaginatedResponse[dto.UserResponse]} "User list"
// @Router /v1/users [get]
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	params := dto.ParsePagination(r)

	res, meta, err := h.uc.List(r.Context(), params)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Users fetched successfully"), response.WithData(res), response.WithMeta(meta))
}

// CreateUser creates a new user within the current organization.
// @Summary Create user
// @Description Add a new user to the current organization (Admin/SuperAdmin only)
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param request body dto.CreateUserRequest true "User details"
// @Success 201 {object} response.Envelope{data=dto.UserResponse} "User created"
// @Failure 400 {object} response.Envelope "Validation error"
// @Router /v1/users [post]
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req dto.CreateUserRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	user, err := h.uc.CreateUser(r.Context(), req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusCreated, response.WithMessage("User created successfully"), response.WithData(dto.UserResponse{Code: user.Code, Email: user.Email, Role: string(user.Role)}))
}

// GetUser retrieves a specific user by their public code.
// @Summary Get user details
// @Description Get comprehensive details for a specific user by code
// @Tags Users
// @Security Bearer
// @Produce json
// @Param code path string true "User Public Code"
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "User data"
// @Failure 404 {object} response.Envelope "User not found"
// @Router /v1/users/{code} [get]
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	user, err := h.uc.GetByCode(r.Context(), code)
	if err != nil {
		failError(w, err)
		return
	}

	res := dto.UserResponse{
		Code:                user.Code,
		Name:                user.Name,
		Email:               user.Email,
		Role:                string(user.Role),
		IsActive:            user.IsActive,
		ForcePasswordChange: user.ForcePasswordChange,
		CreatedAt:           user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}
	response.Write(w, http.StatusOK, response.WithMessage("User fetched successfully"), response.WithData(res))
}

// UpdateUser updates a specific user's properties.
// @Summary Update user
// @Description Update details, role, or status for a specific user
// @Tags Users
// @Security Bearer
// @Accept json
// @Produce json
// @Param code path string true "User Public Code"
// @Param request body dto.UpdateUserRequest true "Update details"
// @Success 200 {object} response.Envelope{data=dto.UserResponse} "Updated user"
// @Router /v1/users/{code} [put]
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	var req dto.UpdateUserRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	user, err := h.uc.UpdateUser(r.Context(), code, req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("User updated successfully"), response.WithData(dto.UserResponse{Code: user.Code, Email: user.Email}))
}

// DeactivateUser soft-deletes or deactivates a user.
// @Summary Deactivate user
// @Description Mark a user as inactive and revoke access
// @Tags Users
// @Security Bearer
// @Produce json
// @Param code path string true "User Public Code"
// @Success 200 {object} response.Envelope "User deactivated"
// @Router /v1/users/{code} [delete]
func (h *UserHandler) DeactivateUser(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")

	if err := h.uc.DeactivateUser(r.Context(), code); err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("User deactivated"))
}
