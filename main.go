// main.go

package main

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/seojoonrp/toodo-backend/internal/config"
	"github.com/seojoonrp/toodo-backend/internal/handler"
	"github.com/seojoonrp/toodo-backend/internal/repository"
	"github.com/seojoonrp/toodo-backend/internal/service"
	"github.com/seojoonrp/toodo-backend/pkg/apperr"
)

// @title Toodo Backend API
// @version 1.0
// @description 투우두의 백엔드 서버 API 문서입니다.
// @host localhost:8080
// @BasePath /api/v1
func main() {
	cfg := config.Load()
	conn, err := sql.Open("pgx", cfg.DBURL)
	if err != nil {
		log.Fatalf("Failed to connect to the database: %v", err)
	}
	if err := conn.Ping(); err != nil {
		log.Fatalf("Failed to ping the database: %v", err)
	}

	userRepo := repository.NewUserRepository(conn)
	userService := service.NewUserService(userRepo)
	userHandler := handler.NewUserHandler(userService)

	e := echo.New()
	e.HTTPErrorHandler = apperr.GlobalErrorHandler
	e.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
		Format: "[\033[32m${time_rfc3339}\033[0m] ${status} | ${latency_human} | ${method} ${uri}\n",
	}))
	e.Use(middleware.Recover())

	handler.RegisterRoutes(e, userHandler)

	e.Logger.Fatal(e.Start(":" + cfg.Port))
}
