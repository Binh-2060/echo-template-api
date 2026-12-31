package app

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
)

// registerRoutes is the one place that lists every feature in the API.
func registerRoutes(e *echo.Echo, db *database.DB) {
	e.GET("/health", func(c *echo.Context) error {
		return httpx.Success(c, http.StatusOK, "ok")
	})

	v1 := e.Group("/api/v1")

	// repository -> service -> handler -> routes
	exampleRepo := example.NewRepository(db)
	exampleService := example.NewService(db, exampleRepo)
	example.SetExampleRoutes(v1, example.NewHandler(exampleService))

	// Next feature: build it the same way, then order.RegisterRoutes(v1, ...)
}
