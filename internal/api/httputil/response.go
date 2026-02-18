// internal/api/httputil/response.go

package httputil

import "github.com/labstack/echo/v4"

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Code    string      `json:"code,omitempty"`
}

func Success(c echo.Context, code int, data interface{}) error {
	return c.JSON(code, APIResponse{
		Success: true,
		Data:    data,
	})
}
