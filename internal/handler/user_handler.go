// internal/handler/user_handler.go

package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/domain"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type UserHandler struct {
	svc domain.UserService
}

func NewUserHandler(svc domain.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// CreateUser 회원가입 API
// @Summary 회원가입
// @Description 새로운 유저를 등록합니다.
// @Tags User
// @Accept json
// @Produce json
// @Param user body domain.RegisterRequest true "회원가입 요청 정보"
// @Success 201 {object} utils.APIResponse{data=domain.User} "회원가입 성공"
// @Failure 400 {object} utils.APIResponse "잘못된 요청 형식"
// @Failure 409 {object} utils.APIResponse "이미 존재하는 유저"
// @Router /users [post]
func (h *UserHandler) CreateUser(c echo.Context) error {
	var req domain.RegisterRequest
	if err := c.Bind(&req); err != nil {
		return utils.BadRequest(err, "INVALID_JSON_FORMAT")
	}

	user, err := h.svc.Register(c.Request().Context(), req)
	if err != nil {
		return err
	}

	return utils.Success(c, http.StatusCreated, user)
}
