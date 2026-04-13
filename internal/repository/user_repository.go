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

// UserRepository defines the contract for user data persistence.
type UserRepository interface {
	FindByID(ctx context.Context, id int64) (*entity.User, error)
	FindByCode(ctx context.Context, code string) (*entity.User, error)
	FindByEmail(ctx context.Context, email string) (*entity.User, error) // Global unique
	Save(ctx context.Context, user *entity.User) (*entity.User, error)
	Update(ctx context.Context, user *entity.User) (*entity.User, error)
	Deactivate(ctx context.Context, id int64) error
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, orgID int64, params dto.PaginationParams) ([]*entity.User, int64, error)
}

type userRepository struct {
	db *pgxpool.Pool
}

// NewUserRepository returns Postgres implementation using BIGSERIAL and unique Codes.
func NewUserRepository(db *pgxpool.Pool) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) FindByID(ctx context.Context, id int64) (*entity.User, error) {
	const q = `
		SELECT id, org_id, code, name, email, password_hash, force_password_change, role,
		       is_active, last_login_at, created_at, updated_at, deleted_at
		FROM users WHERE id = $1 AND deleted_at IS NULL`
	return r.scanRow(ctx, q, id)
}

func (r *userRepository) FindByCode(ctx context.Context, code string) (*entity.User, error) {
	const q = `
		SELECT id, org_id, code, name, email, password_hash, force_password_change, role,
		       is_active, last_login_at, created_at, updated_at, deleted_at
		FROM users WHERE code = $1 AND deleted_at IS NULL`
	return r.scanRow(ctx, q, code)
}

func (r *userRepository) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	const q = `
		SELECT id, org_id, code, name, email, password_hash, force_password_change, role,
		       is_active, last_login_at, created_at, updated_at, deleted_at
		FROM users WHERE email = $1 AND deleted_at IS NULL`
	return r.scanRow(ctx, q, email)
}

func (r *userRepository) scanRow(ctx context.Context, sql string, args ...any) (*entity.User, error) {
	var u entity.User
	err := r.db.QueryRow(ctx, sql, args...).Scan(
		&u.ID, &u.OrgID, &u.Code, &u.Name, &u.Email, &u.PasswordHash, &u.ForcePasswordChange,
		&u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrUserNotFound
	}
	return &u, err
}

func (r *userRepository) Save(ctx context.Context, u *entity.User) (*entity.User, error) {
	const q = `
		INSERT INTO users (org_id, code, name, email, password_hash, role, force_password_change, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at`
	err := r.db.QueryRow(ctx, q,
		u.OrgID, u.Code, u.Name, u.Email, u.PasswordHash, u.Role, u.ForcePasswordChange, u.IsActive,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)
	return u, err
}

func (r *userRepository) Update(ctx context.Context, u *entity.User) (*entity.User, error) {
	const q = `
		UPDATE users
		SET name=$1, email=$2, role=$3, is_active=$4, password_hash=$5, force_password_change=$6, last_login_at=$7, updated_at=NOW()
		WHERE id=$8 AND deleted_at IS NULL
		RETURNING updated_at`
	err := r.db.QueryRow(ctx, q,
		u.Name, u.Email, u.Role, u.IsActive, u.PasswordHash, u.ForcePasswordChange, u.LastLoginAt, u.ID,
	).Scan(&u.UpdatedAt)
	return u, err
}

func (r *userRepository) Deactivate(ctx context.Context, id int64) error {
	const q = `UPDATE users SET is_active=false, updated_at=NOW() WHERE id=$1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, q, id)
	return err
}

func (r *userRepository) Delete(ctx context.Context, id int64) error {
	const q = `UPDATE users SET deleted_at=NOW() WHERE id=$1 AND deleted_at IS NULL`
	_, err := r.db.Exec(ctx, q, id)
	return err
}

func (r *userRepository) List(ctx context.Context, orgID int64, params dto.PaginationParams) ([]*entity.User, int64, error) {
	var total int64

	baseWhere := "WHERE deleted_at IS NULL AND org_id = $1"
	queryArgs := []interface{}{orgID}

	if params.Search != "" {
		baseWhere += fmt.Sprintf(" AND (name ILIKE $%d OR email ILIKE $%d)", len(queryArgs)+1, len(queryArgs)+2)
		searchPattern := "%" + params.Search + "%"
		queryArgs = append(queryArgs, searchPattern, searchPattern)
	}

	countQ := fmt.Sprintf(`SELECT COUNT(*) FROM users %s`, baseWhere)
	if err := r.db.QueryRow(ctx, countQ, queryArgs...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listQ := fmt.Sprintf(`
		SELECT id, org_id, code, name, email, password_hash, force_password_change, role,
		       is_active, last_login_at, created_at, updated_at, deleted_at
		FROM users %s
		ORDER BY %s %s LIMIT $%d OFFSET $%d`,
		baseWhere, params.Sort, params.Order, len(queryArgs)+1, len(queryArgs)+2)

	queryArgs = append(queryArgs, params.Limit, (params.Page-1)*params.Limit)

	rows, err := r.db.Query(ctx, listQ, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		var u entity.User
		if err := rows.Scan(
			&u.ID, &u.OrgID, &u.Code, &u.Name, &u.Email, &u.PasswordHash, &u.ForcePasswordChange,
			&u.Role, &u.IsActive, &u.LastLoginAt, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
		); err != nil {
			return nil, 0, err
		}
		users = append(users, &u)
	}

	return users, total, rows.Err()
}
