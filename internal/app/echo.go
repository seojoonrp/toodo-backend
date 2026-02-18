// internal/app/echo.go

package app

import (
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/seojoonrp/toodo-backend/internal/api/httputil"
	appMiddleware "github.com/seojoonrp/toodo-backend/internal/api/middleware"
)

type CustomValidator struct {
	validator *validator.Validate
}

func (v *CustomValidator) Validate(i interface{}) error {
	if err := v.validator.Struct(i); err != nil {
		return httputil.BadRequest(err, "VALIDATION_ERROR")
	}
	return nil
}

func NewEchoInstance() *echo.Echo {
	e := echo.New()

	e.HideBanner = true
	e.Validator = &CustomValidator{validator: validator.New()}
	e.HTTPErrorHandler = appMiddleware.GlobalErrorHandler

	e.Use(middleware.Recover())
	e.Use(getCustomLogger())

	return e
}

func getCustomLogger() echo.MiddlewareFunc {
	return middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogValuesFunc: func(c echo.Context, v middleware.RequestLoggerValues) error {
			var statusColor, methodColor string
			reset := "\033[0m"

			switch {
			case v.Status >= 500:
				statusColor = "\033[31m"
			case v.Status >= 400:
				statusColor = "\033[33m"
			default:
				statusColor = "\033[32m"
			}

			switch v.Method {
			case "GET":
				methodColor = "\033[34m"
			case "POST":
				methodColor = "\033[32m"
			case "PATCH", "PUT":
				methodColor = "\033[33m"
			case "DELETE":
				methodColor = "\033[31m"
			default:
				methodColor = reset
			}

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
	})
}
