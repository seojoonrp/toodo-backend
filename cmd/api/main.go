// cmd/api/main.go

package main

import (
	"context"
	"log"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/seojoonrp/toodo-backend/internal/api"
	"github.com/seojoonrp/toodo-backend/internal/api/handler"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	"github.com/seojoonrp/toodo-backend/internal/app"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/db/sqlc"
	"github.com/seojoonrp/toodo-backend/internal/service"
)

type Validator struct {
	validator *validator.Validate
}

func (v *Validator) Validate(i interface{}) error {
	if err := v.validator.Struct(i); err != nil {
		return httputil.BadRequest(err, "VALIDATION_ERROR")
	}
	return nil
}

// @title Toodo Backend API
// @version 1.0
// @description 투우두의 백엔드 서버 API 문서입니다.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	config.Load()

	pool, err := pgxpool.New(context.Background(), config.AppConfig.DBURL)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer pool.Close()

	e := app.NewEchoInstance()

	queries := sqlc.New(pool)

	userService := service.NewUserService(queries)
	authService := service.NewAuthService(queries)
	reminderService := service.NewReminderService(queries)

	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	reminderHandler := handler.NewReminderHandler(reminderService)

	api.RegisterRoutes(
		e,
		userHandler,
		authHandler,
		reminderHandler,
	)

	e.Logger.Fatal(e.Start(":" + config.AppConfig.Port))
}
