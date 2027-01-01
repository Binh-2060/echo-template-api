package app

import (
	"net/http"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/cache"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// registerRoutes is the one place that lists every feature in the API.
func registerRoutes(e *echo.Echo, db *database.DB, appCache *cache.Cache, tokens *token.Manager, log *zap.Logger) {
	e.GET("/health", func(c *echo.Context) error {
		return httpx.Success(c, http.StatusOK, "ok")
	})

	v1 := e.Group("/api/v1")
	requireAuth := middleware.RequireAuth(tokens)

	// repository -> service -> handler -> routes
	exampleRepo := example.NewRepository(db)
	exampleService := example.NewService(db, exampleRepo, tokens, log)
	example.SetExampleRoutes(v1, example.NewHandler(exampleService), requireAuth)

	// Next feature: build it the same way, then order.RegisterRoutes(v1, ...)

	// Redis is ready to use: pass appCache to any service that needs it.
	//   orderService := order.NewService(db, orderRepo, appCache, log)
	// and in the service, cache a read for 5 minutes:
	//   cache.Remember(ctx, s.cache, "order:"+id, 5*time.Minute, func(ctx context.Context) (Order, error) {
	//       return s.store.FindByID(ctx, id)
	//   })

	// Signed-in users only: protect single routes as example does, or mount the feature on this group instead of v1.
	// Unknown paths under /api/v1 then answer 401 instead of 404 without a token.
	//   private := v1.Group("", requireAuth)
	//   order.RegisterRoutes(private, ...)
}
