package entity

import (
	"time"

	"github.com/guregu/null/v6"
)

// User represents the core user domain object.
// No JSON tags, no ORM tags — pure domain model.
type User struct {
	ID                  int64
	OrgID               int64
	Code                string
	Name                string
	Email               string
	PasswordHash        string
	ForcePasswordChange bool
	Role                UserRole
	IsActive            bool
	LastLoginAt         null.Time
	DeletedAt           null.Time
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

// UserRole represents the role enum for users (RBAC).
type UserRole string

const (
	RoleSuperAdmin UserRole = "super_admin"
	RoleAdmin      UserRole = "admin"
	RoleEmployee   UserRole = "employee"
)

// HasRole checks whether the user has one of the required roles.
func (u *User) HasRole(roles ...UserRole) bool {
	for _, role := range roles {
		if u.Role == role {
			return true
		}
	}
	return false
}

// IsDeleted checks whether the user has been soft-deleted.
func (u *User) IsDeleted() bool {
	return u.DeletedAt.Valid
}
