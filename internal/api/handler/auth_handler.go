// internal/api/handler/auth_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/api/dto"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/domain"
)

type AuthHandler struct {
	svc domain.AuthService
}

func NewAuthHandler(svc domain.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// GoogleLogin 구글 로그인 API
// @Summary 구글 로그인
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.GoogleLoginRequest true "구글 로그인 요청 정보"
// @Success 200 {object} httputil.APIResponse{data=dto.AuthResponse}
// @Router /auth/google [post]
func (h *AuthHandler) GoogleLogin(c echo.Context) error {
	var req dto.GoogleLoginRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	result, err := h.svc.GoogleLogin(c.Request().Context(), req.IDToken)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewAuthResponse(result))
}

// KakaoLogin 카카오 로그인 API
// @Summary 카카오 로그인
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.KakaoLoginRequest true "카카오 로그인 요청 정보"
// @Success 200 {object} httputil.APIResponse{data=dto.AuthResponse}
// @Router /auth/kakao [post]
func (h *AuthHandler) KakaoLogin(c echo.Context) error {
	var req dto.KakaoLoginRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	result, err := h.svc.KakaoLogin(c.Request().Context(), req.AccessToken)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewAuthResponse(result))
}

// AppleLogin 애플 로그인 API
// @Summary 애플 로그인
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.AppleLoginRequest true "애플 로그인 요청 정보"
// @Success 200 {object} httputil.APIResponse{data=dto.AuthResponse}
// @Router /auth/apple [post]
func (h *AuthHandler) AppleLogin(c echo.Context) error {
	var req dto.AppleLoginRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	result, err := h.svc.AppleLogin(c.Request().Context(), req.IdentityToken, req.AuthorizationCode)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewAuthResponse(result))
}

// CreateTestUser 테스트 유저 생성 API (개발 전용)
// @Summary 테스트 유저 생성
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.CreateTestUserRequest true "테스트 유저 정보"
// @Success 201 {object} httputil.APIResponse{data=dto.AuthResponse}
// @Router /auth/test-user [post]
func (h *AuthHandler) CreateTestUser(c echo.Context) error {
	if config.AppConfig.AppEnv != "development" {
		return c.NoContent(http.StatusNotFound)
	}

	var req dto.CreateTestUserRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	result, err := h.svc.CreateTestUser(c.Request().Context(), req.Email)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusCreated, dto.NewAuthResponse(result))
}
