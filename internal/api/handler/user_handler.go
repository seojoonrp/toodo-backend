// internal/api/handler/user_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/api/dto"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/domain"
)

type UserHandler struct {
	svc domain.UserService
}

func NewUserHandler(svc domain.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// AgreeToTerms 약관 동의 API
// @Summary 약관 동의
// @Tags User
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} httputil.APIResponse{data=dto.UserResponse}
// @Router /users/me/terms [patch]
func (h *UserHandler) AgreeToTerms(c echo.Context) error {
	userID := c.Get("userID").(string)

	user, err := h.svc.AgreeToTerms(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewUserResponse(user))
}

// SetProfile 프로필 설정 API
// @Summary 프로필 설정
// @Tags User
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param request body dto.SetProfileRequest true "프로필 설정 요청 정보"
// @Success 200 {object} httputil.APIResponse{data=dto.UserResponse}
// @Router /users/me/profile [patch]
func (h *UserHandler) SetProfile(c echo.Context) error {
	userID := c.Get("userID").(string)

	var req dto.SetProfileRequest
	if err := c.Bind(&req); err != nil {
		return httputil.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	user, err := h.svc.SetProfile(c.Request().Context(), userID, req.Nickname, req.ProfileColor)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewUserResponse(user))
}

// GetMe 내 정보 조회 API
// @Summary 내 정보 조회
// @Tags User
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} httputil.APIResponse{data=dto.UserResponse}
// @Router /users/me [get]
func (h *UserHandler) GetMe(c echo.Context) error {
	userID := c.Get("userID").(string)

	user, err := h.svc.GetByID(c.Request().Context(), userID)
	if err != nil {
		return err
	}

	return httputil.Success(c, http.StatusOK, dto.NewUserResponse(user))
}

// DeleteMe 회원 탈퇴 API
// @Summary 회원 탈퇴
// @Tags User
// @Produce json
// @Security ApiKeyAuth
// @Success 204 "탈퇴 성공"
// @Router /users/me [delete]
func (h *UserHandler) DeleteMe(c echo.Context) error {
	userID := c.Get("userID").(string)

	if err := h.svc.Delete(c.Request().Context(), userID); err != nil {
		return err
	}

	return c.NoContent(http.StatusNoContent)
}
