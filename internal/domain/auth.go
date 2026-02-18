// internal/domain/auth.go

package domain

import "context"

type AuthService interface {
	GoogleLogin(ctx context.Context, idToken string) (*AuthResult, error)
	KakaoLogin(ctx context.Context, accessToken string) (*AuthResult, error)
	AppleLogin(ctx context.Context, identityToken string, authorizationCode string) (*AuthResult, error)
	CreateTestUser(ctx context.Context, email string) (*AuthResult, error)
}

type AuthResult struct {
	User  *User
	Token string
}
