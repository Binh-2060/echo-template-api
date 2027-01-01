package app

import (
	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/platform/cache"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
	"github.com/Binh-2060/echo-template-api/internal/platform/logger"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// New builds the Echo instance with its middleware and routes.
func New(db *database.DB, appCache *cache.Cache, tokens *token.Manager, log *zap.Logger) *echo.Echo {
	e := echo.New()

	//logging
	e.Logger = logger.Slog(log)

	//Error Handler
	e.HTTPErrorHandler = httpx.ErrorHandler

	// middlewares
	middleware.SetRequestId(e)
	middleware.SetRequestLogger(e, log)
	middleware.SetRecover(e)
	middleware.SetSecure(e)
	//can remove it
	middleware.SetGzip(e)

	//routes
	registerRoutes(e, db, appCache, tokens, log)

	return e
}
