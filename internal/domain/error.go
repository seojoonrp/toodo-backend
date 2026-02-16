// internal/domain/error.go

package domain

import "errors"

var (
	ErrInvalidUUID = errors.New("invalid UUID format")
	ErrNotFound    = errors.New("resource not found")
)
