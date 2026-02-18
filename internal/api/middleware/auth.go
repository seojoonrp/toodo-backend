// internal/middleware/auth.go

package middleware

import (
	"errors"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/utils"
)

func Auth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return httputil.Unauthorized(errors.New("missing header"), "MISSING_OR_INVALID_TOKEN")
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")

			userID, err := utils.VerifyJWTToken(tokenString)
			if err != nil {
				return httputil.Unauthorized(err, "INVALID_TOKEN")
			}

			c.Set("userID", userID)
			return next(c)
		}
	}
}
