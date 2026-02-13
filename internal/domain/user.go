// internal/domain/user.go

package domain

import (
	"context"
	"time"

	"github.com/seojoonrp/toodo-backend/internal/db"
)

type UserRepository interface {
	CreateUser(ctx context.Context, arg db.CreateUserParams) (*User, error)
}

type UserService interface {
	Register(ctx context.Context, req RegisterRequest) (*User, error)
}

type User struct {
	ID        string     `json:"id"`
	Email     *string    `json:"email"`
	Nickname  string     `json:"nickname"`
	Provider  string     `json:"provider"`
	SocialID  string     `json:"social_id"`
	IsAgreed  bool       `json:"is_agreed"`
	AgreedAt  *time.Time `json:"agreed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type RegisterRequest struct {
	Email             string `json:"email" binding:"required,email"`
	Nickname          string `json:"nickname" binding:"required"`
	Provider          string `json:"provider" binding:"required"`
	SocialID          string `json:"social_id" binding:"required"`
	AppleRefreshToken string `json:"apple_refresh_token,omitempty"`
}
