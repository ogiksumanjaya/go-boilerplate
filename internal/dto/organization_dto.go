package dto

import "github.com/guregu/null/v6"

// OrganizationResponse represents an organization object exposed publicly.
type OrganizationResponse struct {
	Code      string      `json:"code"`
	Name      string      `json:"name"`
	Address   null.String `json:"address"`
	Phone     null.String `json:"phone"`
	Email     null.String `json:"email"`
	LogoURL   null.String `json:"logo_url"`
	IsActive  bool        `json:"is_active"`
	CreatedAt string      `json:"created_at"`
}

// CreateOrganizationRequest captures tenant bootstrap payloads.
type CreateOrganizationRequest struct {
	Name    string `json:"name"     validate:"required,min=2,max=255"`
	Address string `json:"address"  validate:"omitempty,max=1000"`
	Phone   string `json:"phone"    validate:"omitempty,max=20"`
	Email   string `json:"email"    validate:"omitempty,email"`
	LogoURL string `json:"logo_url" validate:"omitempty,url"`
}

// UpdateOrganizationRequest captures updates for properties via patchy semantics.
type UpdateOrganizationRequest struct {
	Name     null.String `json:"name"       validate:"omitempty,min=2,max=255"`
	Address  null.String `json:"address"    validate:"omitempty,max=1000"`
	Phone    null.String `json:"phone"      validate:"omitempty,max=20"`
	Email    null.String `json:"email"      validate:"omitempty,email"`
	LogoURL  null.String `json:"logo_url"   validate:"omitempty,url"`
	IsActive null.Bool   `json:"is_active"  validate:"omitempty"`
}
