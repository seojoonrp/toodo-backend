// main.go

package main

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/go-playground/validator/v10"
	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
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

	userRepo := repository.NewUserRepository(conn)
	reminderRepo := repository.NewReminderRepository(conn)

	userService := service.NewUserService(userRepo)
	authService := service.NewAuthService(userRepo)
	reminderService := service.NewReminderService(reminderRepo)

	userHandler := handler.NewUserHandler(userService)
	authHandler := handler.NewAuthHandler(authService)
	reminderHandler := handler.NewReminderHandler(reminderService)

	e := echo.New()

	e.HTTPErrorHandler = utils.GlobalErrorHandler
	e.Validator = &Validator{validator: validator.New()}

	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			var statusColor, methodColor string
			reset := "\033[0m"

			switch {
			case v.Status >= 500:
				statusColor = "\033[31m" // Red
			case v.Status >= 400:
				statusColor = "\033[33m" // Yellow
			default:
				statusColor = "\033[32m" // Green
			}

			switch v.Method {
			case "GET":
				methodColor = "\033[34m" // Blue
			case "POST":
				methodColor = "\033[32m" // Green
			case "PATCH", "PUT":
				methodColor = "\033[33m" // Yellow
			case "DELETE":
				methodColor = "\033[31m" // Red
			default:
				methodColor = reset
			}

			// 시간 | 메서드 | URI | 상태 | 지연시간
			line := fmt.Sprintf("%s | %s%-7s%s | %-25s | %s%d%s | %v",
				v.StartTime.Format("15:04:05"),
				methodColor, v.Method, reset,
				v.URI,
				statusColor, v.Status, reset,
				v.Latency,
			)

			if v.Error != nil {
				fmt.Printf("%s\n  └─ \033[31mERR:\033[0m %v\n", line, v.Error)
			} else {
				fmt.Println(line)
			}
			return nil
		},
		LogURI: true, LogStatus: true, LogMethod: true, LogLatency: true, LogError: true,
	}))

	e.HideBanner = true
	e.HTTPErrorHandler = func(err error, c echo.Context) {
		c.Echo().DefaultHTTPErrorHandler(err, c)
	}

	e.Use(middleware.Recover())

	handler.RegisterRoutes(
		e,
		userHandler,
		authHandler,
		reminderHandler,
	)

	e.Logger.Fatal(e.Start(":" + config.AppConfig.Port))
}
