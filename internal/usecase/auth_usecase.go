package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/gixtech/go-boilerplate/config"
	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/gixtech/go-boilerplate/pkg/generator"
	"github.com/gixtech/go-boilerplate/pkg/token"
)

type AuthUseCase interface {
	Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error)
	RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (dto.TokenResponse, error)
	Logout(ctx context.Context, userCode string) error
	ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) (string, error) // Returns token for test
	ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error
}

type authUseCase struct {
	userRepo   repository.UserRepository
	orgRepo    repository.OrganizationRepository
	authRepo   repository.AuthRepository
	tokenStore repository.TokenStore
	tokenSvc   *token.JWT
	cfg        config.JWTConfig
}

func NewAuthUseCase(
	userRepo repository.UserRepository,
	orgRepo repository.OrganizationRepository,
	authRepo repository.AuthRepository,
	tokenStore repository.TokenStore,
	tokenSvc *token.JWT,
	cfg config.JWTConfig,
) AuthUseCase {
	return &authUseCase{
		userRepo:   userRepo,
		orgRepo:    orgRepo,
		authRepo:   authRepo,
		tokenStore: tokenStore,
		tokenSvc:   tokenSvc,
		cfg:        cfg,
	}
}

func hashToken(t string) string {
	h := sha256.New()
	h.Write([]byte(t))
	return hex.EncodeToString(h.Sum(nil))
}

func (uc *authUseCase) Login(ctx context.Context, req dto.LoginRequest) (dto.LoginResponse, error) {
	var emptyResp dto.LoginResponse

	user, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return emptyResp, entity.ErrInvalidCredential
	}

	if !user.IsActive {
		return emptyResp, entity.ErrUserInactive
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return emptyResp, entity.ErrInvalidCredential
	}

	org, err := uc.orgRepo.FindByID(ctx, user.OrgID)
	if err != nil || !org.IsActive {
		return emptyResp, entity.ErrInvalidCredential
	}

	// Update last_login
	user.LastLoginAt.Valid = true
	user.LastLoginAt.Time = time.Now()
	_, _ = uc.userRepo.Update(ctx, user)

	accToken, err := uc.tokenSvc.GenerateAccessToken(user.ID, user.Code, org.ID, org.Code, string(user.Role))
	if err != nil {
		return emptyResp, fmt.Errorf("generate access token: %w", err)
	}

	refToken, err := uc.tokenSvc.GenerateRefreshToken(user.ID, user.Code, org.ID, org.Code, string(user.Role))
	if err != nil {
		return emptyResp, fmt.Errorf("generate refresh token: %w", err)
	}

	// Store refresh token hash in Redis
	err = uc.tokenStore.StoreRefreshToken(ctx, user.Code, hashToken(refToken), uc.cfg.RefreshTTL)
	if err != nil {
		return emptyResp, fmt.Errorf("store token: %w", err)
	}

	resp := dto.LoginResponse{
		TokenResponse: dto.TokenResponse{
			AccessToken:  accToken,
			RefreshToken: refToken,
			ExpiresIn:    int64(uc.cfg.AccessTTL.Seconds()),
		},
		ForcePasswordChange: user.ForcePasswordChange,
	}
	return resp, nil
}

func (uc *authUseCase) RefreshToken(ctx context.Context, req dto.RefreshTokenRequest) (dto.TokenResponse, error) {
	var emptyResp dto.TokenResponse

	claims, err := uc.tokenSvc.ValidateRefreshToken(req.RefreshToken)
	if err != nil {
		return emptyResp, entity.ErrUnauthorized
	}

	thash := hashToken(req.RefreshToken)
	if !uc.tokenStore.ValidateRefreshToken(ctx, claims.UserCode, thash) {
		return emptyResp, entity.ErrUnauthorized
	}

	// Token valid, revoke old and generate new
	_ = uc.tokenStore.RevokeRefreshToken(ctx, claims.UserCode, thash)

	accToken, err := uc.tokenSvc.GenerateAccessToken(claims.UserID, claims.UserCode, claims.OrgID, claims.OrgCode, claims.Role)
	if err != nil {
		return emptyResp, err
	}

	newRefToken, err := uc.tokenSvc.GenerateRefreshToken(claims.UserID, claims.UserCode, claims.OrgID, claims.OrgCode, claims.Role)
	if err != nil {
		return emptyResp, err
	}

	_ = uc.tokenStore.StoreRefreshToken(ctx, claims.UserCode, hashToken(newRefToken), uc.cfg.RefreshTTL)

	return dto.TokenResponse{
		AccessToken:  accToken,
		RefreshToken: newRefToken,
		ExpiresIn:    int64(uc.cfg.AccessTTL.Seconds()),
	}, nil
}

func (uc *authUseCase) Logout(ctx context.Context, userCode string) error {
	return uc.tokenStore.RevokeAllRefreshTokens(ctx, userCode)
}

func (uc *authUseCase) ForgotPassword(ctx context.Context, req dto.ForgotPasswordRequest) (string, error) {
	user, err := uc.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		// return success mask to prevent enumeration attacks
		return "", nil
	}

	tokenValue := generator.GenerateToken(64)
	entry := &entity.PasswordResetToken{
		UserID:    user.ID,
		Token:     tokenValue,
		ExpiresAt: time.Now().Add(uc.cfg.PasswordResetTTL),
	}

	err = uc.authRepo.SavePasswordResetToken(ctx, entry)
	if err != nil {
		return "", err
	}

	// In real-world, send email here. E.g. email.SendReset(req.Email, tokenValue)
	return tokenValue, nil
}

func (uc *authUseCase) ResetPassword(ctx context.Context, req dto.ResetPasswordRequest) error {
	t, err := uc.authRepo.FindValidPasswordResetToken(ctx, req.Token)
	if err != nil {
		return err
	}

	user, err := uc.userRepo.FindByID(ctx, t.UserID)
	if err != nil || !user.IsActive {
		return entity.ErrInvalidResetToken
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	user.ForcePasswordChange = false // reset flag since user changed it explicitly
	_, err = uc.userRepo.Update(ctx, user)
	if err != nil {
		return err
	}

	// Mark used and revoke all login sessions across devices
	_ = uc.authRepo.MarkPasswordResetTokenUsed(ctx, t.ID)
	_ = uc.tokenStore.RevokeAllRefreshTokens(ctx, user.Code)

	return nil
}
