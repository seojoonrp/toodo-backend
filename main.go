// main.go

package main

import (
	"database/sql"
	"log"

	"github.com/go-playground/validator/v10"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/seojoonrp/toodo-backend/internal/app"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/handler"
	"github.com/seojoonrp/toodo-backend/internal/repository"
	"github.com/seojoonrp/toodo-backend/internal/service"
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

type Validator struct {
	validator *validator.Validate
}

func (v *Validator) Validate(i interface{}) error {
	if err := v.validator.Struct(i); err != nil {
		return utils.BadRequest(err, "VALIDATION_ERROR")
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

	conn, err := sql.Open("pgx", config.AppConfig.DBURL)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	defer conn.Close()

	if err := conn.Ping(); err != nil {
		log.Fatalf("Failed to ping the database: %v", err)
	}

	e := app.NewEchoInstance()

	userRepo := repository.NewUserRepository(conn)
	reminderRepo := repository.NewReminderRepository(conn)

	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo)
	reminderService := service.NewReminderService(reminderRepo)

	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	reminderHandler := handler.NewReminderHandler(reminderService)

	handler.RegisterRoutes(
		e,
		userHandler,
		authHandler,
		reminderHandler,
	)

	e.Logger.Fatal(e.Start(":" + config.AppConfig.Port))
}
