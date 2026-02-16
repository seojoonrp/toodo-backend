// internal/handler/user_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/apperr"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type UserHandler struct {
	svc domain.UserService
}

func NewUserHandler(svc domain.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// CreateUser 유저 최초 생성 API
// @Summary 유저 최초 생성
// 소셜 로그인 직후 필수 정보만으로 유저를 생성합니다.
// @Tags User
// @Accept json
// @Produce json
// @Param request body domain.CreateUserRequest true "유저 생성 요청 정보"
// @Success 201 {object} utils.APIResponse{data=domain.User} "생성 성공"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /users [post]
func (h *UserHandler) CreateUser(c echo.Context) error {
	var req domain.CreateUserRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	user, err := h.svc.CreateBasicUser(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusCreated, user)
}

// AgreeToTerms 약관 동의 API
// @Summary 약관 동의
// 헤더의 JWT 토큰을 기반으로 해당 유저의 약관 동의 상태를 업데이트합니다.
// @Tags User
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.APIResponse{data=domain.User} "동의 완료"
// @Failure 401 {object} utils.APIResponse "인증 실패"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /users/me/terms [patch]
func (h *UserHandler) AgreeToTerms(c echo.Context) error {
	userID := c.Get("userID").(string)

	user, err := h.svc.AgreeToTerms(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, user)
}

// SetProfile 프로필 설정 API
// @Summary 프로필 설정
// 닉네임과 프로필 색상을 설정하여 가입 절차를 마무리합니다.
// @Tags User
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body domain.SetProfileRequest true "프로필 설정 요청 정보"
// @Success 200 {object} utils.APIResponse{data=domain.User} "설정 완료"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 401 {object} utils.APIResponse "인증 실패"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /users/me/profile [patch]
func (h *UserHandler) SetProfile(c echo.Context) error {
	userID := c.Get("userID").(string)

	var req domain.SetProfileRequest
	if err := c.Bind(&req); err != nil {
		return apperr.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	user, err := h.svc.SetProfile(c.Request().Context(), userID, req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, user)
}

// GetMe 내 정보 조회 API
// @Summary 내 정보 조회
// @Description 현재 로그인한 유저의 상세 정보를 조회합니다.
// @Tags User
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.APIResponse{data=domain.User} "조회 성공"
// @Failure 401 {object} utils.APIResponse "인증 실패"
// @Failure 404 {object} utils.APIResponse "유저를 찾을 수 없음"
// @Router /users/me [get]
func (h *UserHandler) GetMe(c echo.Context) error {
	userID := c.Get("userID").(string)

	user, err := h.svc.GetUserByID(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusOK, user)
}

// DeleteMe 회원 탈퇴 API
// @Summary 회원 탈퇴
// @Description 현재 로그인한 유저의 계정과 연관된 모든 데이터를 삭제합니다.
// @Tags User
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 204 "탈퇴 성공 (데이터 없음)"
// @Failure 401 {object} utils.APIResponse "인증 실패"
// @Failure 500 {object} utils.APIResponse "서버 내부 오류"
// @Router /users/me [delete]
func (h *UserHandler) DeleteMe(c echo.Context) error {
	userID := c.Get("userID").(string)

	err := h.svc.DeleteUser(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
