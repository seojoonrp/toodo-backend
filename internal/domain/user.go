// internal/domain/user.go

package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, email string, provider string, socialID string) (*User, error)
	AgreeToTerms(ctx context.Context, id string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	GetBySocial(ctx context.Context, provider string, socialID string) (*User, error)
	SetProfile(ctx context.Context, id string, nickname string, profileColor string) (*User, error)
	UpdateAppleRefreshToken(ctx context.Context, id string, token string) error
	Delete(ctx context.Context, id string) error
}

type UserService interface {
	AgreeToTerms(ctx context.Context, userID string) (*User, error)
	SetProfile(ctx context.Context, userID string, req SetProfileRequest) (*User, error)
	GetByID(ctx context.Context, userID string) (*User, error)
	Delete(ctx context.Context, userID string) error
}

type User struct {
	ID           string     `json:"id"`
	Email        *string    `json:"email,omitempty" extensions:"x-nullable"`
	Nickname     *string    `json:"nickname,omitempty" extensions:"x-nullable"`
	ProfileColor *string    `json:"profile_color,omitempty" extensions:"x-nullable"`
	Provider     string     `json:"provider"`
	SocialID     string     `json:"social_id"`
	IsAgreed     bool       `json:"is_agreed"`
	AgreedAt     *time.Time `json:"agreed_at,omitempty" extensions:"x-nullable"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type SetProfileRequest struct {
	Nickname     string `json:"nickname" binding:"required"`
	ProfileColor string `json:"profile_color" binding:"required"`
}
