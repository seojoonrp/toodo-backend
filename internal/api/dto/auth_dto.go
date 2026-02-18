// internal/api/dto/auth_dto.go

package dto

import "github.com/seojoonrp/toodo-backend/internal/domain"

// Request DTOs

type GoogleLoginRequest struct {
	IDToken string `json:"idToken" validate:"required"`
}

type KakaoLoginRequest struct {
	AccessToken string `json:"accessToken" validate:"required"`
}

type AppleLoginRequest struct {
	IdentityToken     string `json:"identityToken" validate:"required"`
	AuthorizationCode string `json:"authorizationCode,omitempty"`
}

type CreateTestUserRequest struct {
	Email string `json:"email" validate:"omitempty,email"`
}

// Response DTOs

type AuthResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}

func NewAuthResponse(result *domain.AuthResult) AuthResponse {
	return AuthResponse{
		User:  NewUserResponse(result.User),
		Token: result.Token,
	}
}
