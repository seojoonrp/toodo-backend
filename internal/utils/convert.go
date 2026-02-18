// internal/utils/convert.go

package utils

import "github.com/google/uuid"

// StringToPtr converts a string to a pointer; returns nil if the string is empty.
func StringToPtr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// UUIDPtrToStrPtr converts a *uuid.UUID to a *string.
func UUIDPtrToStrPtr(u *uuid.UUID) *string {
	if u == nil {
		return nil
	}
	s := u.String()
	return &s
}

// StrPtrToUUIDPtr converts a *string to a *uuid.UUID.
func StrPtrToUUIDPtr(s *string) (*uuid.UUID, error) {
	if s == nil {
		return nil, nil
	}
	parsed, err := uuid.Parse(*s)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
