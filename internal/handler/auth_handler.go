// internal/handler/auth_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type AuthHandler struct {
	svc domain.AuthService
}

func NewAuthHandler(svc domain.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// GoogleLogin 구글 로그인 API
// @Summary 구글 로그인
// @Description 구글 ID 토큰을 검증하고 로그인 또는 회원가입을 처리합니다.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body domain.GoogleLoginRequest true "구글 로그인 요청 정보"
// @Success 200 {object} utils.APIResponse{data=domain.AuthResponse} "로그인 성공"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 401 {object} utils.APIResponse "유효하지 않은 토큰"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /auth/google [post]
func (h *AuthHandler) GoogleLogin(c echo.Context) error {
	var req domain.GoogleLoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	res, err := h.svc.GoogleLogin(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, res)
}

// KakaoLogin 카카오 로그인 API
// @Summary 카카오 로그인
// @Description 카카오 액세스 토큰을 검증하고 로그인 또는 회원가입을 처리합니다.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body domain.KakaoLoginRequest true "카카오 로그인 요청 정보"
// @Success 200 {object} utils.APIResponse{data=domain.AuthResponse} "로그인 성공"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 401 {object} utils.APIResponse "만료되거나 유효하지 않은 카카오 토큰"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /auth/kakao [post]
func (h *AuthHandler) KakaoLogin(c echo.Context) error {
	var req domain.KakaoLoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	res, err := h.svc.KakaoLogin(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, res)
}

// AppleLogin 애플 로그인 API
// @Summary 애플 로그인
// @Description 애플 Identity 토큰을 검증하고 로그인 또는 회원가입을 처리합니다.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body domain.AppleLoginRequest true "애플 로그인 요청 정보"
// @Success 200 {object} utils.APIResponse{data=domain.AuthResponse} "로그인 성공"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 401 {object} utils.APIResponse "유효하지 않은 애플 토큰"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /auth/apple [post]
func (h *AuthHandler) AppleLogin(c echo.Context) error {
	var req domain.AppleLoginRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	res, err := h.svc.AppleLogin(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, res)
}

// CreateTestUser 테스트 유저 생성 API
// @Summary 테스트 유저 생성 (디버그 전용)
// @Description 개발 환경에서 테스트 유저를 생성합니다.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body domain.CreateTestUserRequest true "테스트 유저 정보"
// @Success 201 {object} utils.APIResponse{data=domain.AuthResponse}
// @Router /auth/test-user [post]
func (h *AuthHandler) CreateTestUser(c echo.Context) error {
	if config.AppConfig.AppEnv != "development" {
		return c.NoContent(http.StatusNotFound)
	}

	var req domain.CreateTestUserRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	res, err := h.svc.CreateTestUser(c.Request().Context(), req)
	if err != nil {
		return err
	}

	token, err := utils.GenerateJWTToken(res.User.ID)
	if err != nil {
		return utils.Internal(err, "FAILED_TO_GENERATE_TOKEN")
	}

	res.Token = token
	return utils.Success(c, http.StatusCreated, res)
}
