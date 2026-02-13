// internal/handler/router.go

package handler

import "github.com/labstack/echo/v4"

func RegisterRoutes(e *echo.Echo, userHandler *UserHandler) {
	v1 := e.Group("/api/v1")

	userGroup := v1.Group("/users")
	userGroup.POST("", userHandler.CreateUser)
}
