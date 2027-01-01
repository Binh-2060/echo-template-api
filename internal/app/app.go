package app

import (
	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
	"github.com/Binh-2060/echo-template-api/internal/platform/logger"
)

// New builds the Echo instance with its middleware and routes.
func New(db *database.DB, log *zap.Logger) *echo.Echo {
	e := echo.New()
	e.Logger = logger.Slog(log)
	e.HTTPErrorHandler = httpx.ErrorHandler

	// middlewares
	middleware.SetRequestId(e)
	middleware.SetRequestLogger(e, log)
	middleware.SetRecover(e)
	middleware.SetSecure(e)

	//routes
	registerRoutes(e, db)

	return e
}
