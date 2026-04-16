package domain

import "errors"

var (
	ErrNotFound      = errors.New("company not found")
	ErrAlreadyExists = errors.New("company with this name already exists")
)

type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

func NewValidationError(msg string) *ValidationError {
	return &ValidationError{Message: msg}
}
