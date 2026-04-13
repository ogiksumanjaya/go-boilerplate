package usecase

import (
	"context"

	"golang.org/x/crypto/bcrypt"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/middleware"
	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/gixtech/go-boilerplate/pkg/audit"
	"github.com/gixtech/go-boilerplate/pkg/generator"
	"github.com/gixtech/go-boilerplate/pkg/response"
)

// UserUseCase abstracts internal user ops mapping to multi-tenant bounds.
type UserUseCase interface {
	GetByCode(ctx context.Context, code string) (*entity.User, error)
	CreateUser(ctx context.Context, req dto.CreateUserRequest) (*entity.User, error)
	UpdateUser(ctx context.Context, code string, req dto.UpdateUserRequest) (*entity.User, error)
	DeactivateUser(ctx context.Context, code string) error
	ChangePassword(ctx context.Context, code string, req dto.ChangePasswordRequest) error
	List(ctx context.Context, params dto.PaginationParams) (dto.PaginatedResponse[dto.UserResponse], *response.Meta, error)
}

type userUseCase struct {
	userRepo  repository.UserRepository
	auditRepo repository.AuditLogRepository
}

func NewUserUseCase(userRepo repository.UserRepository, auditRepo repository.AuditLogRepository) UserUseCase {
	return &userUseCase{
		userRepo:  userRepo,
		auditRepo: auditRepo,
	}
}

// ensureTenancy restricts fetching cross-boundary users, unless superadmin.
func (uc *userUseCase) ensureTenancy(ctx context.Context, u *entity.User) error {
	reqOrgID := middleware.GetOrgID(ctx)
	reqRole := middleware.GetUserRole(ctx)

	if reqRole != string(entity.RoleSuperAdmin) {
		if reqOrgID == 0 || u.OrgID != reqOrgID {
			return entity.ErrOrgNotFound // avoid enumerated discovery of other tenant users
		}
	}
	return nil
}

func (uc *userUseCase) GetByCode(ctx context.Context, code string) (*entity.User, error) {
	u, err := uc.userRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if err := uc.ensureTenancy(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (uc *userUseCase) CreateUser(ctx context.Context, req dto.CreateUserRequest) (*entity.User, error) {
	orgID := middleware.GetOrgID(ctx)
	if orgID == 0 {
		return nil, entity.ErrOrgNotFound
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		OrgID:               orgID,
		Code:                generator.GenerateCode(10),
		Name:                req.Name,
		Email:               req.Email,
		PasswordHash:        string(hashed),
		ForcePasswordChange: true,
		Role:                entity.UserRole(req.Role),
		IsActive:            true,
	}

	saved, err := uc.userRepo.Save(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = audit.LogAction(ctx, uc.auditRepo, "CREATE", "users", saved.ID, nil, saved)
	return saved, nil
}

func (uc *userUseCase) UpdateUser(ctx context.Context, code string, req dto.UpdateUserRequest) (*entity.User, error) {
	user, err := uc.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	oldUser := *user

	if req.Name.Valid {
		user.Name = req.Name.String
	}
	if req.Role.Valid {
		user.Role = entity.UserRole(req.Role.String)
	}
	if req.IsActive.Valid {
		user.IsActive = req.IsActive.Bool
	}

	updated, err := uc.userRepo.Update(ctx, user)
	if err != nil {
		return nil, err
	}

	_ = audit.LogAction(ctx, uc.auditRepo, "UPDATE", "users", updated.ID, oldUser, updated)
	return updated, nil
}

func (uc *userUseCase) DeactivateUser(ctx context.Context, code string) error {
	user, err := uc.GetByCode(ctx, code)
	if err != nil {
		return err
	}

	err = uc.userRepo.Deactivate(ctx, user.ID)
	if err == nil {
		_ = audit.LogAction(ctx, uc.auditRepo, "DEACTIVATE", "users", user.ID, user, nil)
	}
	return err
}

func (uc *userUseCase) ChangePassword(ctx context.Context, code string, req dto.ChangePasswordRequest) error {
	user, err := uc.GetByCode(ctx, code)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.OldPassword)); err != nil {
		return entity.ErrInvalidCredential
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user.PasswordHash = string(hashed)
	user.ForcePasswordChange = false
	_, err = uc.userRepo.Update(ctx, user)

	if err == nil {
		_ = audit.LogAction(ctx, uc.auditRepo, "CHANGE_PASSWORD", "users", user.ID, nil, nil)
	}
	return err
}

func (uc *userUseCase) List(ctx context.Context, params dto.PaginationParams) (dto.PaginatedResponse[dto.UserResponse], *response.Meta, error) {
	orgID := middleware.GetOrgID(ctx)

	users, total, err := uc.userRepo.List(ctx, orgID, params)
	if err != nil {
		return dto.PaginatedResponse[dto.UserResponse]{}, nil, err
	}

	var res []dto.UserResponse
	for _, u := range users {
		res = append(res, dto.UserResponse{
			Code:                u.Code,
			Name:                u.Name,
			Email:               u.Email,
			Role:                string(u.Role),
			IsActive:            u.IsActive,
			ForcePasswordChange: u.ForcePasswordChange,
			CreatedAt:           u.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	items, meta := dto.NewPaginated(res, total, params)
	return items, meta, nil
}
