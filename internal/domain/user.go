// internal/domain/user.go

package domain

import (
	"context"
	"time"
)

type UserService interface {
	AgreeToTerms(ctx context.Context, userID string) (*User, error)
	SetProfile(ctx context.Context, userID string, nickname string, profileColor string) (*User, error)
	GetByID(ctx context.Context, userID string) (*User, error)
	Delete(ctx context.Context, userID string) error
}

type User struct {
	ID           string     `json:"id"`
	Email        *string    `json:"email,omitempty"`
	Nickname     *string    `json:"nickname,omitempty"`
	ProfileColor *string    `json:"profileColor,omitempty"`
	Provider     string     `json:"provider"`
	SocialID     string     `json:"socialId"`
	IsAgreed     bool       `json:"isAgreed"`
	AgreedAt     *time.Time `json:"agreedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}
