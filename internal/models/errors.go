package models

import "errors"

var (
	// ErrClauseNotFound is returned when a clause is not found in the database
	ErrClauseNotFound = errors.New("clause not found")

	// ErrInvalidConfig is returned when the configuration is invalid
	ErrInvalidConfig = errors.New("invalid configuration")

	// ErrScenarioNotFound is returned when a scenario is not found
	ErrScenarioNotFound = errors.New("scenario not found")

	// ErrEmptyClauseList is returned when the clause list is empty
	ErrEmptyClauseList = errors.New("clause list is empty")

	// ErrInvalidDuration is returned when the duration is invalid
	ErrInvalidDuration = errors.New("invalid duration")

	// ErrInvalidInspectionType is returned when the inspection type is invalid
	ErrInvalidInspectionType = errors.New("invalid inspection type")
)

// ValidationError represents a validation error with details
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return e.Field + ": " + e.Message
}

// NewValidationError creates a new ValidationError
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Field:   field,
		Message: message,
	}
}
