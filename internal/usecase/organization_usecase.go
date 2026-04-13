package usecase

import (
	"context"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
	"github.com/gixtech/go-boilerplate/internal/repository"
	"github.com/gixtech/go-boilerplate/pkg/audit"
	"github.com/gixtech/go-boilerplate/pkg/generator"
	"github.com/gixtech/go-boilerplate/pkg/response"
	"github.com/guregu/null/v6"
)

type OrganizationUseCase interface {
	Create(ctx context.Context, req dto.CreateOrganizationRequest) (*entity.Organization, error)
	GetByCode(ctx context.Context, code string) (*entity.Organization, error)
	Update(ctx context.Context, code string, req dto.UpdateOrganizationRequest) (*entity.Organization, error)
	Delete(ctx context.Context, code string) error
	List(ctx context.Context, params dto.PaginationParams) (dto.PaginatedResponse[dto.OrganizationResponse], *response.Meta, error)
}

type organizationUseCase struct {
	orgRepo   repository.OrganizationRepository
	auditRepo repository.AuditLogRepository
}

func NewOrganizationUseCase(orgRepo repository.OrganizationRepository, auditRepo repository.AuditLogRepository) OrganizationUseCase {
	return &organizationUseCase{
		orgRepo:   orgRepo,
		auditRepo: auditRepo,
	}
}

func (uc *organizationUseCase) Create(ctx context.Context, req dto.CreateOrganizationRequest) (*entity.Organization, error) {
	org := &entity.Organization{
		Code:     generator.GenerateCode(10),
		Name:     req.Name,
		IsActive: true,
	}

	if req.Address != "" {
		org.Address = null.StringFrom(req.Address)
	}
	if req.Phone != "" {
		org.Phone = null.StringFrom(req.Phone)
	}
	if req.Email != "" {
		org.Email = null.StringFrom(req.Email)
	}
	if req.LogoURL != "" {
		org.LogoURL = null.StringFrom(req.LogoURL)
	}

	saved, err := uc.orgRepo.Save(ctx, org)
	if err != nil {
		return nil, err
	}

	_ = audit.LogAction(ctx, uc.auditRepo, "CREATE", "organizations", saved.ID, nil, saved)
	return saved, nil
}

func (uc *organizationUseCase) GetByCode(ctx context.Context, code string) (*entity.Organization, error) {
	return uc.orgRepo.FindByCode(ctx, code)
}

func (uc *organizationUseCase) Update(ctx context.Context, code string, req dto.UpdateOrganizationRequest) (*entity.Organization, error) {
	org, err := uc.orgRepo.FindByCode(ctx, code)
	if err != nil {
		return nil, err
	}

	oldOrg := *org

	if req.Name.Valid {
		org.Name = req.Name.String
	}
	if req.Address.Valid {
		org.Address = req.Address
	}
	if req.Phone.Valid {
		org.Phone = req.Phone
	}
	if req.Email.Valid {
		org.Email = req.Email
	}
	if req.LogoURL.Valid {
		org.LogoURL = req.LogoURL
	}
	if req.IsActive.Valid {
		org.IsActive = req.IsActive.Bool
	}

	updated, err := uc.orgRepo.Update(ctx, org)
	if err != nil {
		return nil, err
	}

	_ = audit.LogAction(ctx, uc.auditRepo, "UPDATE", "organizations", updated.ID, oldOrg, updated)
	return updated, nil
}

func (uc *organizationUseCase) Delete(ctx context.Context, code string) error {
	org, err := uc.orgRepo.FindByCode(ctx, code)
	if err != nil {
		return err
	}

	err = uc.orgRepo.Delete(ctx, org.ID)
	if err == nil {
		_ = audit.LogAction(ctx, uc.auditRepo, "DELETE", "organizations", org.ID, org, nil)
	}
	return err
}

func (uc *organizationUseCase) List(ctx context.Context, params dto.PaginationParams) (dto.PaginatedResponse[dto.OrganizationResponse], *response.Meta, error) {
	orgs, total, err := uc.orgRepo.List(ctx, params)
	if err != nil {
		return dto.PaginatedResponse[dto.OrganizationResponse]{}, nil, err
	}

	var res []dto.OrganizationResponse
	for _, o := range orgs {
		res = append(res, dto.OrganizationResponse{
			Code:      o.Code,
			Name:      o.Name,
			Address:   o.Address,
			Phone:     o.Phone,
			Email:     o.Email,
			LogoURL:   o.LogoURL,
			IsActive:  o.IsActive,
			CreatedAt: o.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		})
	}

	items, meta := dto.NewPaginated(res, total, params)
	return items, meta, nil
}
