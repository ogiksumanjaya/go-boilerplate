package entity

import (
	"time"

	"github.com/guregu/null/v6"
)

// Organization represents the tenant domain object.
type Organization struct {
	ID        int64
	Code      string
	Name      string
	Address   null.String
	Phone     null.String
	Email     null.String
	LogoURL   null.String
	IsActive  bool
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt null.Time
}

// IsDeleted checks whether the organization has been soft-deleted.
func (o *Organization) IsDeleted() bool {
	return o.DeletedAt.Valid
}
