// internal/api/dto/user_dto.go

package dto

import "github.com/seojoonrp/toodo-backend/internal/domain"

// Request DTOs

type SetProfileRequest struct {
	Nickname     string `json:"nickname" validate:"required"`
	ProfileColor string `json:"profileColor" validate:"required"`
}

// Response DTOs

type UserResponse struct {
	ID           string  `json:"id"`
	Email        *string `json:"email,omitempty"`
	Nickname     *string `json:"nickname,omitempty"`
	ProfileColor *string `json:"profileColor,omitempty"`
	Provider     string  `json:"provider"`
	IsAgreed     bool    `json:"isAgreed"`
}

func NewUserResponse(u *domain.User) UserResponse {
	return UserResponse{
		ID:           u.ID,
		Email:        u.Email,
		Nickname:     u.Nickname,
		ProfileColor: u.ProfileColor,
		Provider:     u.Provider,
		IsAgreed:     u.IsAgreed,
	}
}
