// internal/handler/router.go

package handler

import (
	"github.com/labstack/echo/v4"
	_ "github.com/seojoonrp/toodo-backend/docs"
	"github.com/seojoonrp/toodo-backend/internal/middleware"
	echoSwagger "github.com/swaggo/echo-swagger"
)

func RegisterRoutes(
	e *echo.Echo,
	userHandler *UserHandler,
	authHandler *AuthHandler,
	reminderHandler *ReminderHandler,
) {
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	v1 := e.Group("/api/v1")

	authGroup := v1.Group("/auth")
	authGroup.POST("/google", authHandler.GoogleLogin)
	authGroup.POST("/kakao", authHandler.KakaoLogin)
	authGroup.POST("/apple", authHandler.AppleLogin)
	authGroup.POST("/test-user", authHandler.CreateTestUser)

	userGroup := v1.Group("/users")
	userGroup.Use(middleware.Auth())
	userGroup.PATCH("/me/terms", userHandler.AgreeToTerms)
	userGroup.PATCH("/me/profile", userHandler.SetProfile)
	userGroup.GET("/me", userHandler.GetMe)
	userGroup.DELETE("/me", userHandler.DeleteMe)

	reminderGroup := v1.Group("/reminders")
	reminderGroup.Use(middleware.Auth())
	reminderGroup.POST("", reminderHandler.Create)
	reminderGroup.GET("/:id", reminderHandler.GetByID)
	reminderGroup.GET("", reminderHandler.ListByMonth)
	reminderGroup.PUT("/:id", reminderHandler.Update)
	reminderGroup.DELETE("/:id", reminderHandler.Delete)
}
