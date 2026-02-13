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
