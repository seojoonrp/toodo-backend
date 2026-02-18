// internal/api/middleware/error_handler.go

package middleware

import (
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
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
		_ = c.JSON(code, httputil.APIResponse{
			Success: false,
			Code:    msg,
		})
	}
}
