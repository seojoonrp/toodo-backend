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
	"github.com/seojoonrp/toodo-backend/pkg/utils"
)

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
	if err := conn.Ping(); err != nil {
		log.Fatalf("Failed to ping the database: %v", err)
	}

	userRepo := repository.NewUserRepository(conn)

	userService := service.NewUserService(userRepo)

	userHandler := handler.NewUserHandler(userService)

	e := echo.New()
	e.HTTPErrorHandler = utils.GlobalErrorHandler
	e.Use(middleware.Recover())

	handler.RegisterRoutes(e, userHandler)

	e.Logger.Fatal(e.Start(":" + config.AppConfig.Port))
}
