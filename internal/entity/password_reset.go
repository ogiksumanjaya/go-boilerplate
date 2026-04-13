package entity

import (
	"time"

	"github.com/guregu/null/v6"
)

// PasswordResetToken represents an ephemeral but DB-persisted token mapped to a user for auth recovery.
type PasswordResetToken struct {
	ID        int64
	UserID    int64
	Token     string
	ExpiresAt time.Time
	UsedAt    null.Time
	CreatedAt time.Time
}

// IsValid checks if the token is both unused and not yet expired.
func (t *PasswordResetToken) IsValid() bool {
	if t.UsedAt.Valid {
		return false // token was already consumed
	}
	if time.Now().After(t.ExpiresAt) {
		return false // token is expired
	}
	return true
}
