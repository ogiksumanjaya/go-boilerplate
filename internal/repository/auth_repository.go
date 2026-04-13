package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gixtech/go-boilerplate/internal/entity"
)

// AuthRepository defines the persistence contract for authentication specific states (like password resets).
type AuthRepository interface {
	SavePasswordResetToken(ctx context.Context, entry *entity.PasswordResetToken) error
	FindValidPasswordResetToken(ctx context.Context, token string) (*entity.PasswordResetToken, error)
	MarkPasswordResetTokenUsed(ctx context.Context, id int64) error
}

type authRepository struct {
	db *pgxpool.Pool
}

// NewAuthRepository handles authentication specific non-volatile state.
func NewAuthRepository(db *pgxpool.Pool) AuthRepository {
	return &authRepository{db: db}
}

func (r *authRepository) SavePasswordResetToken(ctx context.Context, entry *entity.PasswordResetToken) error {
	const q = `
		INSERT INTO password_reset_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, created_at`
	return r.db.QueryRow(ctx, q, entry.UserID, entry.Token, entry.ExpiresAt).Scan(&entry.ID, &entry.CreatedAt)
}

func (r *authRepository) FindValidPasswordResetToken(ctx context.Context, token string) (*entity.PasswordResetToken, error) {
	const q = `
		SELECT id, user_id, token, expires_at, used_at, created_at
		FROM password_reset_tokens
		WHERE token = $1 AND used_at IS NULL AND expires_at > NOW()`

	var t entity.PasswordResetToken
	err := r.db.QueryRow(ctx, q, token).Scan(&t.ID, &t.UserID, &t.Token, &t.ExpiresAt, &t.UsedAt, &t.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, entity.ErrInvalidResetToken
	}
	return &t, err
}

func (r *authRepository) MarkPasswordResetTokenUsed(ctx context.Context, id int64) error {
	const q = `UPDATE password_reset_tokens SET used_at = NOW() WHERE id = $1`
	_, err := r.db.Exec(ctx, q, id)
	return err
}
