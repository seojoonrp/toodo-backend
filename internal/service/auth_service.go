// internal/service/auth_service.go

package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
	"google.golang.org/api/idtoken"
)

type authService struct {
	userRepo domain.UserRepository
}

func NewAuthService(userRepo domain.UserRepository) domain.AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) socialLogin(ctx context.Context, provider string, socialID string, email string) (*domain.AuthResponse, error) {
	user, err := s.userRepo.GetBySocial(ctx, provider, socialID)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			user, err = s.userRepo.Create(ctx, email, provider, socialID)
			if err != nil {
				return nil, utils.Internal(err, "FAILED_TO_CREATE_USER")
			}
		} else {
			return nil, utils.Internal(err, "FAILED_TO_FETCH_USER")
		}
	}

	signedToken, err := utils.GenerateJWTToken(user.ID)
	if err != nil {
		return nil, utils.Internal(err, "FAILED_TO_GENERATE_TOKEN")
	}

	return &domain.AuthResponse{
		User:  user,
		Token: signedToken,
	}, nil
}

func (s *authService) GoogleLogin(ctx context.Context, req domain.GoogleLoginRequest) (*domain.AuthResponse, error) {
	webClientID := config.AppConfig.GoogleWebClientID

	payload, err := idtoken.Validate(ctx, req.IDToken, webClientID)
	if err != nil {
		return nil, utils.Unauthorized(err, "INVALID_GOOGLE_TOKEN")
	}

	socialID := payload.Subject
	email, _ := payload.Claims["email"].(string)

	return s.socialLogin(ctx, "GOOGLE", socialID, email)
}

func (s *authService) KakaoLogin(ctx context.Context, req domain.KakaoLoginRequest) (*domain.AuthResponse, error) {
	client := &http.Client{}

	httpReq, err := http.NewRequestWithContext(ctx, "GET", "https://kapi.kakao.com/v2/user/me", nil)
	if err != nil {
		return nil, utils.Internal(err, "FAILED_TO_CREATE_REQUEST")
	}

	httpReq.Header.Set("Authorization", "Bearer "+req.AccessToken)

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, utils.Internal(err, "KAKAO_API_UNREACHABLE")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		errDetail := fmt.Errorf("status: %d, body: %s", resp.StatusCode, string(bodyBytes))

		if resp.StatusCode == http.StatusUnauthorized {
			return nil, utils.Unauthorized(errDetail, "EXPIRED_KAKAO_TOKEN")
		}
		return nil, utils.Internal(errDetail, "KAKAO_API_ERROR")
	}

	var kakaoRes struct {
		ID           int64 `json:"id"`
		KakaoAccount struct {
			Email string `json:"email"`
		} `json:"kakao_account"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&kakaoRes); err != nil {
		return nil, utils.Internal(err, "FAILED_TO_DECODE_KAKAO")
	}

	socialID := strconv.FormatInt(kakaoRes.ID, 10)
	email := kakaoRes.KakaoAccount.Email

	return s.socialLogin(ctx, "KAKAO", socialID, email)
}

func (s *authService) AppleLogin(ctx context.Context, req domain.AppleLoginRequest) (*domain.AuthResponse, error) {
	clientID := config.AppConfig.AppleBundleID
	claims, err := utils.VerifyAppleToken(req.IdentityToken, clientID)
	if err != nil {
		return nil, utils.Unauthorized(err, "INVALID_APPLE_TOKEN")
	}

	socialID, _ := claims["sub"].(string)
	email, _ := claims["email"].(string)

	res, err := s.socialLogin(ctx, "APPLE", socialID, email)
	if err != nil {
		return nil, err
	}

	if req.AuthorizationCode != "" {
		refreshToken, err := utils.GetAppleRefreshToken(req.AuthorizationCode)
		if err == nil {
			err = s.userRepo.UpdateAppleRefreshToken(ctx, res.User.ID, refreshToken)
			if err != nil {
				// 어차피 여기서 에러 나면 뭔가 단단히 잘못된거임
				return nil, utils.Internal(err, "FAILED_TO_UPDATE_APPLE_REFRESH_TOKEN")
			}
		}
	}

	return res, nil
}

func (s *authService) CreateTestUser(ctx context.Context, req domain.CreateTestUserRequest) (*domain.AuthResponse, error) {
	user, err := s.userRepo.Create(ctx, req.Email, "TEST", "t_"+req.Email)
	if err != nil {
		return nil, utils.Internal(err, "DB_ERROR")
	}

	signedToken, err := utils.GenerateJWTToken(user.ID)
	if err != nil {
		return nil, utils.Internal(err, "FAILED_TO_GENERATE_TOKEN")
	}

	return &domain.AuthResponse{
		User:  user,
		Token: signedToken,
	}, nil
}
