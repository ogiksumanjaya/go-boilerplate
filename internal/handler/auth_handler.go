package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/usecase"

	"github.com/gixtech/go-boilerplate/pkg/response"
	"github.com/gixtech/go-boilerplate/pkg/validator"
)

type AuthHandler struct {
	uc usecase.AuthUseCase
	v  *validator.Validator
}

func NewAuthHandler(r chi.Router, authMiddleware func(http.Handler) http.Handler, uc usecase.AuthUseCase, v *validator.Validator) {
	h := &AuthHandler{
		uc: uc,
		v:  v,
	}

	r.Route("/v1/auth", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/refresh", h.RefreshToken)

		r.Post("/forgot-password", h.ForgotPassword)
		r.Post("/reset-password", h.ResetPassword)

		// Protected explicit logout route utilizing the injected router token verifier
		r.With(authMiddleware).Post("/logout", h.Logout)
	})
}

// Login handles user authentication.
// @Summary User login
// @Description Authenticate user and return access/refresh tokens
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login Credentials"
// @Success 200 {object} response.Envelope{data=dto.LoginResponse} "Login Successful"
// @Failure 401 {object} response.Envelope "Invalid Credentials"
// @Router /v1/auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	res, err := h.uc.Login(r.Context(), req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Login successful"), response.WithData(res))
}

// RefreshToken handles token rotation.
// @Summary Refresh access token
// @Description Exchange a valid refresh token for a new access/refresh token pair
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh Token"
// @Success 200 {object} response.Envelope{data=dto.TokenResponse} "Token Refreshed"
// @Failure 401 {object} response.Envelope "Invalid Refresh Token"
// @Router /v1/auth/refresh [post]
func (h *AuthHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req dto.RefreshTokenRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	res, err := h.uc.RefreshToken(r.Context(), req)
	if err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Token refreshed successfully"), response.WithData(res))
}

// Logout handles token invalidation.
// @Summary User logout
// @Description Invalidate the current session and clear refresh tokens
// @Tags Authentication
// @Security Bearer
// @Produce json
// @Success 200 {object} response.Envelope "Logout Successful"
// @Failure 401 {object} response.Envelope "Unauthorized"
// @Router /v1/auth/logout [post]
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	code := middleware.GetUserCode(r.Context())

	if err := h.uc.Logout(r.Context(), code); err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Logout successful"))
}

// ForgotPassword initiates the password reset flow.
// @Summary Forgot password
// @Description Send a password reset token to the user email (returns token in debug mode)
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.ForgotPasswordRequest true "User Email"
// @Success 200 {object} response.Envelope "Reset instructions sent"
// @Router /v1/auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ForgotPasswordRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	token, err := h.uc.ForgotPassword(r.Context(), req)
	if err != nil {
		failError(w, err)
		return
	}

	// For demonstration only, token returned to response payload. Should be emitted to an email task realistically.
	response.Write(w, http.StatusOK, response.WithMessage("Password reset instructions sent"), response.WithData(map[string]string{"debug_token": token}))
}

// ResetPassword completes the password reset flow.
// @Summary Reset password
// @Description Reset user password using a valid reset token
// @Tags Authentication
// @Accept json
// @Produce json
// @Param request body dto.ResetPasswordRequest true "New password and token"
// @Success 200 {object} response.Envelope "Password reset successfully"
// @Failure 400 {object} response.Envelope "Invalid token or password"
// @Router /v1/auth/reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req dto.ResetPasswordRequest
	if err := h.v.BindAndValidate(r, &req); err != nil {
		response.Write(w, http.StatusBadRequest, response.WithError("VALIDATION_FAILED", "Invalid request payload", err))
		return
	}

	if err := h.uc.ResetPassword(r.Context(), req); err != nil {
		failError(w, err)
		return
	}

	response.Write(w, http.StatusOK, response.WithMessage("Password reset successful. Please login with new credentials."))
}
