package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gixtech/go-boilerplate/internal/dto"
	"github.com/gixtech/go-boilerplate/internal/entity"
)

// OrganizationRepository defines the persistence contract for organizations.
type OrganizationRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.Organization, error)
	FindByCode(ctx context.Context, code string) (*entity.Organization, error)
	Save(ctx context.Context, org *entity.Organization) (*entity.Organization, error)
	Update(ctx context.Context, org *entity.Organization) (*entity.Organization, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, params dto.PaginationParams) ([]*entity.Organization, int64, error)
}

type organizationRepository struct {
	db *pgxpool.Pool
}

// NewOrganizationRepository returns a new PG implementation for orgs.
func NewOrganizationRepository(db *pgxpool.Pool) OrganizationRepository {
	return &organizationRepository{db: db}
}

func (r *organizationRepository) FindByID(ctx context.Context, id int64) (*entity.Organization, error) {
	const q = `
		SELECT id, code, name, address, phone, email, logo_url, is_active, created_at, updated_at, deleted_at
		FROM organizations WHERE id = $1 AND deleted_at IS NULL`

	var o entity.Organization
	err := r.db.QueryRow(ctx, q, id).Scan(
		&o.ID, &o.Code, &o.Name, &o.Address, &o.Phone, &o.Email, &o.LogoURL,
		&o.IsActive, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrOrgNotFound
	}
	return &o, err
}

func (r *organizationRepository) FindByCode(ctx context.Context, code string) (*entity.Organization, error) {
	const q = `
		SELECT id, code, name, address, phone, email, logo_url, is_active, created_at, updated_at, deleted_at
		FROM organizations WHERE code = $1 AND deleted_at IS NULL`

	var o entity.Organization
	err := r.db.QueryRow(ctx, q, code).Scan(
		&o.ID, &o.Code, &o.Name, &o.Address, &o.Phone, &o.Email, &o.LogoURL,
		&o.IsActive, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrOrgNotFound
	}
	return &o, err
}

func (r *organizationRepository) Save(ctx context.Context, o *entity.Organization) (*entity.Organization, error) {
	const q = `
		INSERT INTO organizations (code, name, address, phone, email, logo_url)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, is_active, created_at, updated_at`

	err := r.db.QueryRow(ctx, q,
		o.Code, o.Name, o.Address, o.Phone, o.Email, o.LogoURL,
	).Scan(&o.ID, &o.IsActive, &o.CreatedAt, &o.UpdatedAt)

	if err != nil && err.Error() != "" {
		return nil, err
	}

	return o, err
}

func (r *organizationRepository) Update(ctx context.Context, o *entity.Organization) (*entity.Organization, error) {
	const q = `
		UPDATE organizations
		SET name=$1, address=$2, phone=$3, email=$4, logo_url=$5, is_active=$6
		WHERE id=$7 AND deleted_at IS NULL
		RETURNING updated_at`

	err := r.db.QueryRow(ctx, q,
		o.Name, o.Address, o.Phone, o.Email, o.LogoURL, o.IsActive, o.ID,
	).Scan(&o.UpdatedAt)
	return o, err
}

func (r *organizationRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE organizations SET deleted_at=NOW() WHERE id=$1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, q, id)
	return err
}

func (r *organizationRepository) List(ctx context.Context, params dto.PaginationParams) ([]*entity.Organization, int64, error) {
	var total int64

	baseWhere := "WHERE deleted_at IS NULL"
	var queryArgs []interface{}

	if params.Search != "" {
		baseWhere += fmt.Sprintf(" AND (name ILIKE $%d OR code ILIKE $%d)", len(queryArgs)+1, len(queryArgs)+2)
		searchPattern := "%" + params.Search + "%"
		queryArgs = append(queryArgs, searchPattern, searchPattern)
	}

	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM organizations %s`, baseWhere)
	if err := r.db.QueryRow(ctx, countQ, queryArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := fmt.Sprintf(`
		SELECT id, code, name, address, phone, email, logo_url, is_active, created_at, updated_at, deleted_at
		FROM organizations
		%s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`,
		baseWhere, params.Sort, params.Order, len(queryArgs)+1, len(queryArgs)+2)

	queryArgs = append(queryArgs, params.Limit, (params.Page-1)*params.Limit)

	rows, err := r.db.Query(ctx, listQ, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var orgs []*entity.Organization
	for rows.Next() {
		var o entity.Organization
		if err := rows.Scan(
			&o.ID, &o.Code, &o.Name, &o.Address, &o.Phone, &o.Email, &o.LogoURL,
			&o.IsActive, &o.CreatedAt, &o.UpdatedAt, &o.DeletedAt,
		); err != nil {
			return nil, 0, err
		}
		orgs = append(orgs, &o)
	}

	return orgs, total, rows.Err()
}
