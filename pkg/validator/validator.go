package validator

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground/validator with custom error formatting.
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator instance.
func New() *Validator {
	return &Validator{
		validate: validator.New(),
	}
}

// Validate checks the struct against its validation tags.
// Returns nil if valid, or a map of field → error message if invalid.
func (v *Validator) Validate(s interface{}) map[string]string {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	errs := make(map[string]string)
	for _, e := range err.(validator.ValidationErrors) {
		field := strings.ToLower(e.Field())
		errs[field] = formatError(e)
	}

	return errs
}

// formatError converts a FieldError to a human-readable message.
func formatError(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return fmt.Sprintf("%s is required", e.Field())
	case "email":
		return "invalid email format"
	case "min":
		return fmt.Sprintf("minimum length is %s", e.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s", e.Param())
	case "url":
		return "invalid URL format"
	default:
		return fmt.Sprintf("failed on '%s' validation", e.Tag())
	}
}

// BindAndValidate decodes a JSON request body and validates it.
func (v *Validator) BindAndValidate(r *http.Request, s interface{}) map[string]string {
	if err := json.NewDecoder(r.Body).Decode(s); err != nil {
		return map[string]string{"payload": "invalid json payload"}
	}
	return v.Validate(s)
}
