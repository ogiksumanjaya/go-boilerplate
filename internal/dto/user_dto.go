package dto

import "github.com/guregu/null/v6"

// CreateUserRequest is the payload for administrators provisioning user accounts.
type CreateUserRequest struct {
	Name     string `json:"name"     validate:"required,min=2,max=255"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role"     validate:"required,oneof=super_admin admin employee"`
}

// UpdateProfileRequest — users updating their own non-restrictable traits.
type UpdateProfileRequest struct {
	Name null.String `json:"name" validate:"omitempty,min=2,max=255"`
}

// UpdateUserRequest — administrators mutating privileges & activity flags over users.
type UpdateUserRequest struct {
	Name     null.String `json:"name"      validate:"omitempty,min=2,max=255"`
	Role     null.String `json:"role"      validate:"omitempty,oneof=super_admin admin employee"`
	IsActive null.Bool   `json:"is_active" validate:"omitempty"`
}

// ChangePasswordRequest — users rotating their credentials.
type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

// UserResponse is the standard external user representation emphasizing obfuscated IDs.
type UserResponse struct {
	Code                string `json:"code"`
	OrgCode             string `json:"org_code,omitempty"` // populated if joined with organizations
	Name                string `json:"name"`
	Email               string `json:"email"`
	Role                string `json:"role"`
	IsActive            bool   `json:"is_active"`
	ForcePasswordChange bool   `json:"force_password_change"`
	CreatedAt           string `json:"created_at"`
}
