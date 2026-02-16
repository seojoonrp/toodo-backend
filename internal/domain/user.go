// internal/domain/user.go

package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email string, provider string, socialID string) (*User, error)
	AgreeToTerms(ctx context.Context, id string) (*User, error)
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserBySocialID(ctx context.Context, provider string, socialID string) (*User, error)
	SetUserProfile(ctx context.Context, id string, nickname string, profileColor string) (*User, error)
	UpdateAppleRefreshToken(ctx context.Context, id string, token string) error
	DeleteUser(ctx context.Context, id string) error
}

type UserService interface {
	AgreeToTerms(ctx context.Context, userID string) (*User, error)
	SetProfile(ctx context.Context, userID string, req SetProfileRequest) (*User, error)
	GetUserByID(ctx context.Context, userID string) (*User, error)
	DeleteUser(ctx context.Context, userID string) error
}

type User struct {
	ID           string     `json:"id"`
	Email        *string    `json:"email"`
	Nickname     *string    `json:"nickname"`
	ProfileColor string     `json:"profile_color"`
	Provider     string     `json:"provider"`
	SocialID     string     `json:"social_id"`
	IsAgreed     bool       `json:"is_agreed"`
	AgreedAt     *time.Time `json:"agreed_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type CreateUserRequest struct {
	Email             string  `json:"email" binding:"omitempty,email"`
	Provider          string  `json:"provider" binding:"required"`
	SocialID          string  `json:"social_id" binding:"required"`
	AppleRefreshToken *string `json:"apple_refresh_token,omitempty"`
}

type SetProfileRequest struct {
	Nickname     string `json:"nickname" binding:"required"`
	ProfileColor string `json:"profile_color" binding:"required"`
}
