package example

import "github.com/labstack/echo/v5"

// SetExampleRoutes mounts the example endpoint under the given group.
func SetExampleRoutes(g *echo.Group, h *Handler) {
	examples := g.Group("/examples")

	examples.POST("/new", h.Create)
}
