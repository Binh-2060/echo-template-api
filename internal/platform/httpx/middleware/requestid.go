package middleware

import (
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"

	"github.com/Binh-2060/echo-template-api/internal/platform/logger"
)

// SetRequestId gives each request an ID, sent back as X-Request-Id. The ID is
// also stored in the request context, so slog.DebugContext(ctx, ...) logs it.
func SetRequestId(e *echo.Echo) {
	e.Use(middleware.RequestIDWithConfig(middleware.RequestIDConfig{
		RequestIDHandler: func(c *echo.Context, id string) {
			ctx := logger.WithRequestID(c.Request().Context(), id)
			c.SetRequest(c.Request().WithContext(ctx))
		},
	}))
}
