package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/gixtech/go-boilerplate/internal/usecase"
	"github.com/gixtech/go-boilerplate/pkg/validator"
	httpSwagger "github.com/swaggo/http-swagger"

	_ "github.com/gixtech/go-boilerplate/docs"
)

// SetupPublicRoutes registers all public (unauthenticated) route handlers.
func SetupPublicRoutes(r chi.Router, authMW func(http.Handler) http.Handler, authUC usecase.AuthUseCase, v *validator.Validator) {
	NewAuthHandler(r, authMW, authUC, v)
	NewHealthHandler(r)

	// Swagger documentation
	r.Get("/swagger/*", httpSwagger.WrapHandler)
}

// SetupPrivateRoutes registers all private (authenticated) route handlers.
func SetupPrivateRoutes(
	r chi.Router,
	orgUC usecase.OrganizationUseCase,
	userUC usecase.UserUseCase,
	auditRepo repository.AuditLogRepository,
	v *validator.Validator,
) {
	NewOrganizationHandler(r, orgUC, v)
	NewUserHandler(r, userUC, v)
	NewAuditHandler(r, auditRepo)
}
