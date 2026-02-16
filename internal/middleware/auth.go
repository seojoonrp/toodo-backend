// internal/middleware/auth.go

package middleware

import (
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v4"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

func Auth(secretKey string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
				return utils.Unauthorized(errors.New("missing header"), "MISSING_OR_INVALID_TOKEN")
			}

			tokenString := strings.TrimPrefix(authHeader, "Bearer ")
			token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
				if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, utils.Unauthorized(errors.New("unexpected signing method"), "UNEXPECTED_SIGNING_METHOD")
				}
				return []byte(secretKey), nil
			})

			if err != nil || !token.Valid {
				return utils.Unauthorized(err, "INVALID_TOKEN")
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				return utils.Unauthorized(errors.New("invalid claims"), "INVALID_CLAIMS")
			}

			userID, ok := claims["user_id"].(string)
			if !ok {
				return utils.Unauthorized(errors.New("missing user_id"), "USER_ID_NOT_FOUND")
			}

			c.Set("userID", userID)
			return next(c)
		}
	}
}
