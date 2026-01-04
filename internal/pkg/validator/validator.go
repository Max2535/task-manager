package validator

import (
	"errors"
	"strings"
)

// ValidationError represents a validation error
type ValidationError struct {
	Field   string
	Message string
}

// Error implements the error interface
func (e ValidationError) Error() string {
	return e.Message
}

// Validator provides validation utilities
type Validator struct {
	errors []ValidationError
}

// New creates a new validator
func New() *Validator {
	return &Validator{
		errors: make([]ValidationError, 0),
	}
}

// Required checks if a string field is not empty
func (v *Validator) Required(field, value string) {
	if strings.TrimSpace(value) == "" {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: field + " is required",
		})
	}
}

// MinLength checks if a string has minimum length
func (v *Validator) MinLength(field, value string, minLength int) {
	if len(strings.TrimSpace(value)) < minLength {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: field + " must be at least " + string(rune(minLength)) + " characters",
		})
	}
}

// MaxLength checks if a string has maximum length
func (v *Validator) MaxLength(field, value string, maxLength int) {
	if len(value) > maxLength {
		v.errors = append(v.errors, ValidationError{
			Field:   field,
			Message: field + " must be at most " + string(rune(maxLength)) + " characters",
		})
	}
}

// IsValid checks if validation passed
func (v *Validator) IsValid() bool {
	return len(v.errors) == 0
}

// Errors returns all validation errors
func (v *Validator) Errors() []ValidationError {
	return v.errors
}

// Error returns a combined error message
func (v *Validator) Error() error {
	if v.IsValid() {
		return nil
	}

	messages := make([]string, len(v.errors))
	for i, err := range v.errors {
		messages[i] = err.Message
	}

	return errors.New(strings.Join(messages, "; "))
}
