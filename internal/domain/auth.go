// internal/domain/auth.go

package domain

import "context"

type AuthService interface {
	LoginWithGoogle(ctx context.Context, req GoogleLoginRequest) (*AuthResponse, error)
	LoginWithKakao(ctx context.Context, req KakaoLoginRequest) (*AuthResponse, error)
	LoginWithApple(ctx context.Context, req AppleLoginRequest) (*AuthResponse, error)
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
