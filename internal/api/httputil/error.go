// internal/api/httputil/error.go

package httputil

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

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
