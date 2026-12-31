package app

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
)

// New builds the Echo instance with its middleware and routes.
func New(db *database.DB) *echo.Echo {
	e := echo.New()
	e.HTTPErrorHandler = httpx.ErrorHandler

	// middlewares
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())

	//routes
	registerRoutes(e, db)

	return e
}
