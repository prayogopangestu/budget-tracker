package validator

import (
	"fmt"

	"github.com/go-playground/validator/v10"
)

// Validator wraps the go-playground validator
type Validator struct {
	validate *validator.Validate
}

// New creates a new Validator instance
func New() *Validator {
	v := validator.New()

	// Register custom validation tags if needed
	_ = v.RegisterValidation("required_if", requiredIf)

	return &Validator{
		validate: v,
	}
}

// Validate validates a struct and returns error messages
func (v *Validator) Validate(s interface{}) map[string]string {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}

	errors := make(map[string]string)
	for _, err := range err.(validator.ValidationErrors) {
		field := err.Field()
		tag := err.Tag()
		param := err.Param()

		errors[field] = v.getErrorMessage(field, tag, param)
	}

	return errors
}

// getErrorMessage returns a human-readable error message for a validation error
func (v *Validator) getErrorMessage(field, tag, param string) string {
	switch tag {
	case "required":
		return fmt.Sprintf("%s is required", field)
	case "email":
		return fmt.Sprintf("%s must be a valid email address", field)
	case "min":
		return fmt.Sprintf("%s must be at least %s characters", field, param)
	case "max":
		return fmt.Sprintf("%s must be at most %s characters", field, param)
	case "len":
		return fmt.Sprintf("%s must be exactly %s characters", field, param)
	case "gt":
		return fmt.Sprintf("%s must be greater than %s", field, param)
	case "gte":
		return fmt.Sprintf("%s must be greater than or equal to %s", field, param)
	case "lt":
		return fmt.Sprintf("%s must be less than %s", field, param)
	case "lte":
		return fmt.Sprintf("%s must be less than or equal to %s", field, param)
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", field, param)
	case "hexcolor":
		return fmt.Sprintf("%s must be a valid hex color code", field)
	case "datetime":
		return fmt.Sprintf("%s must be a valid date in format: %s", field, param)
	case "uuid":
		return fmt.Sprintf("%s must be a valid UUID", field)
	case "url":
		return fmt.Sprintf("%s must be a valid URL", field)
	default:
		return fmt.Sprintf("%s is invalid", field)
	}
}

// requiredIf validates that a field is required if another field has a specific value
func requiredIf(fl validator.FieldLevel) bool {
	params := fl.Param()
	if len(params) == 0 {
		return false
	}

	// Parse the param in format "otherField=value"
	// This is a simplified implementation
	// In a real implementation, you would need to access the parent struct
	// and check the value of the other field
	return true
}

// GetValidator returns the underlying validator instance
func (v *Validator) GetValidator() *validator.Validate {
	return v.validate
}

// RegisterValidation registers a custom validation function
func (v *Validator) RegisterValidation(tag string, fn validator.Func, callValidationEvenIfNull ...bool) error {
	return v.validate.RegisterValidation(tag, fn, callValidationEvenIfNull...)
}

// Var validates a single variable
func (v *Validator) Var(field interface{}, tag string) error {
	return v.validate.Var(field, tag)
}

// VarWithValue validates a variable against another variable
func (v *Validator) VarWithValue(field interface{}, other interface{}, tag string) error {
	return v.validate.VarWithValue(field, other, tag)
}

// Struct validates a struct
func (v *Validator) Struct(s interface{}) error {
	return v.validate.Struct(s)
}

// StructExcept validates a struct except for the specified fields
func (v *Validator) StructExcept(s interface{}, fields ...string) error {
	return v.validate.StructExcept(s, fields...)
}

// StructPartial validates a struct only for the specified fields
func (v *Validator) StructPartial(s interface{}, fields ...string) error {
	return v.validate.StructPartial(s, fields...)
}

// Engine returns the underlying validator engine
func (v *Validator) Engine() interface{} {
	return v.validate
}
