// pkg/apperr/error.go

package apperr

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

func GlobalErrorHandler(err error, c echo.Context) {
	code := http.StatusInternalServerError
	msg := "INTERNAL_SERVER_ERROR"

	if he, ok := err.(*echo.HTTPError); ok {
		code = he.Code
		msg = fmt.Sprintf("%v", he.Message)

		if he.Internal != nil {
			c.Logger().Errorf("Internal error: %v", he.Internal)
		}
	}

	if !c.Response().Committed {
		_ = c.JSON(code, APIResponse{
			Success: false,
			Code:    msg,
		})
	}
}

func Internal(err error, msg string) error {
	return echo.NewHTTPError(http.StatusInternalServerError, msg).SetInternal(err)
}

func BadRequest(err error, msg string) error {
	return echo.NewHTTPError(http.StatusBadRequest, msg).SetInternal(err)
}

func NotFound(err error, msg string) error {
	return echo.NewHTTPError(http.StatusNotFound, msg).SetInternal(err)
}

func Unauthorized(err error, msg string) error {
	return echo.NewHTTPError(http.StatusUnauthorized, msg).SetInternal(err)
}

func Forbidden(err error, msg string) error {
	return echo.NewHTTPError(http.StatusForbidden, msg).SetInternal(err)
}

func Conflict(err error, msg string) error {
	return echo.NewHTTPError(http.StatusConflict, msg).SetInternal(err)
}
