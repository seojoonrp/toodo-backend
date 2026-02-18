// internal/service/auth_service.go

package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/internal/utils"
	"google.golang.org/api/idtoken"
)

type authService struct {
	queries *sqlc.Queries
}

func NewAuthService(queries *sqlc.Queries) domain.AuthService {
	return &authService{queries: queries}
}

func (s *authService) socialLogin(ctx context.Context, provider string, socialID string, email string) (*domain.AuthResult, error) {
	dbUser, err := s.queries.GetUserBySocialID(ctx, sqlc.GetUserBySocialIDParams{
		Provider: provider,
		SocialID: socialID,
	})
	if err != nil {
		if err != pgx.ErrNoRows {
			return nil, httputil.Internal(err, "FAILED_TO_FETCH_USER")
		}
		dbUser, err = s.queries.CreateUser(ctx, sqlc.CreateUserParams{
			Email:    utils.StringToPtr(email),
			Provider: provider,
			SocialID: socialID,
		})
		if err != nil {
			return nil, httputil.Internal(err, "FAILED_TO_CREATE_USER")
		}
	}

	user := toDomainUser(dbUser)

	signedToken, err := utils.GenerateJWTToken(user.ID)
	if err != nil {
		return nil, httputil.Internal(err, "FAILED_TO_GENERATE_TOKEN")
	}

	return &domain.AuthResult{
		User:  user,
		Token: signedToken,
	}, nil
}

func (s *authService) GoogleLogin(ctx context.Context, idToken string) (*domain.AuthResult, error) {
	webClientID := config.AppConfig.GoogleWebClientID

	payload, err := idtoken.Validate(ctx, idToken, webClientID)
	if err != nil {
		return nil, httputil.Unauthorized(err, "INVALID_GOOGLE_TOKEN")
	}

	socialID := payload.Subject
	email, _ := payload.Claims["email"].(string)

	return s.socialLogin(ctx, "GOOGLE", socialID, email)
}

func (s *authService) KakaoLogin(ctx context.Context, accessToken string) (*domain.AuthResult, error) {
	client := &http.Client{}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", "https://kapi.kakao.com/v2/user/me", nil)
	if err != nil {
		return nil, httputil.Internal(err, "FAILED_TO_CREATE_REQUEST")
	}

	httpReq.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, httputil.Internal(err, "KAKAO_API_UNREACHABLE")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errDetail := fmt.Errorf("status: %d, body: %s", resp.StatusCode, string(bodyBytes))

		if resp.StatusCode == http.StatusUnauthorized {
			return nil, httputil.Unauthorized(errDetail, "EXPIRED_KAKAO_TOKEN")
		}
		return nil, httputil.Internal(errDetail, "KAKAO_API_ERROR")
	}

	var kakaoRes struct {
		ID           int64 `json:"id"`
		KakaoAccount struct {
			Email string `json:"email"`
		} `json:"kakao_account"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&kakaoRes); err != nil {
		return nil, httputil.Internal(err, "FAILED_TO_DECODE_KAKAO")
	}

	socialID := strconv.FormatInt(kakaoRes.ID, 10)
	email := kakaoRes.KakaoAccount.Email

	return s.socialLogin(ctx, "KAKAO", socialID, email)
}

func (s *authService) AppleLogin(ctx context.Context, identityToken string, authorizationCode string) (*domain.AuthResult, error) {
	clientID := config.AppConfig.AppleBundleID
	claims, err := utils.VerifyAppleToken(identityToken, clientID)
	if err != nil {
		return nil, httputil.Unauthorized(err, "INVALID_APPLE_TOKEN")
	}

	socialID, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)

	res, err := s.socialLogin(ctx, "APPLE", socialID, email)
	if err != nil {
		return nil, err
	}

	if authorizationCode != "" {
		refreshToken, err := utils.GetAppleRefreshToken(authorizationCode)
		if err == nil {
			parsedID, err := uuid.Parse(res.User.ID)
			if err != nil {
				return nil, httputil.Internal(err, "INVALID_USER_ID")
			}
			if err := s.queries.UpdateAppleRefreshToken(ctx, sqlc.UpdateAppleRefreshTokenParams{
				ID:                parsedID,
				AppleRefreshToken: &refreshToken,
			}); err != nil {
				return nil, httputil.Internal(err, "FAILED_TO_UPDATE_APPLE_REFRESH_TOKEN")
			}
		}
	}

	return res, nil
}

func (s *authService) CreateTestUser(ctx context.Context, email string) (*domain.AuthResult, error) {
	dbUser, err := s.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Email:    utils.StringToPtr(email),
		Provider: "TEST",
		SocialID: "t_" + email,
	})
	if err != nil {
		return nil, httputil.Internal(err, "DB_ERROR")
	}

	user := toDomainUser(dbUser)

	signedToken, err := utils.GenerateJWTToken(user.ID)
	if err != nil {
		return nil, httputil.Internal(err, "FAILED_TO_GENERATE_TOKEN")
	}

	return &domain.AuthResult{
		User:  user,
		Token: signedToken,
	}, nil
}
