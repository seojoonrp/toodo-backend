// internal/domain/auth.go

package domain

import "context"

type AuthService interface {
	GoogleLogin(ctx context.Context, req GoogleLoginRequest) (*AuthResponse, error)
	KakaoLogin(ctx context.Context, req KakaoLoginRequest) (*AuthResponse, error)
	AppleLogin(ctx context.Context, req AppleLoginRequest) (*AuthResponse, error)
	CreateTestUser(ctx context.Context, req CreateTestUserRequest) (*AuthResponse, error)
}

type AuthResponse struct {
	User  *User  `json:"user"`
	Token string `json:"token"`
}

type GoogleLoginRequest struct {
	IDToken string `json:"id_token" binding:"required"`
}

type KakaoLoginRequest struct {
	AccessToken string `json:"access_token" binding:"required"`
}

type AppleLoginRequest struct {
	IdentityToken     string `json:"identity_token" binding:"required"`
	AuthorizationCode string `json:"authorization_code,omitempty"`
}

type CreateTestUserRequest struct {
	Email string `json:"email" binding:"omitempty,email"`
}
