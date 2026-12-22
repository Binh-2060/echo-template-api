package middleware

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func SetBodyLimit(e *echo.Echo) {
	e.Use(middleware.BodyLimit(20_097_152)) // define with you want
}
