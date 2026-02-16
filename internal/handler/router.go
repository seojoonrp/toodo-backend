// internal/handler/router.go

package handler

import (
	"github.com/labstack/echo/v4"
	_ "github.com/seojoonrp/toodo-backend/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func RegisterRoutes(e *echo.Echo, userHandler *UserHandler) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	v1 := e.Group("/api/v1")

	userGroup := v1.Group("/users")
	userGroup.PATCH("/me/terms", userHandler.AgreeToTerms)
	userGroup.PATCH("/me/profile", userHandler.SetProfile)
	userGroup.GET("/me", userHandler.GetMe)
	userGroup.DELETE("/me", userHandler.DeleteMe)
}
