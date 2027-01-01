package example

import "github.com/labstack/echo/v5"

// SetExampleRoutes mounts the example endpoints under the given group.
// requireAuth protects the routes that need a signed-in user.
func SetExampleRoutes(g *echo.Group, h *Handler, requireAuth echo.MiddlewareFunc) {
	examples := g.Group("/examples")

	examples.POST("/new", h.Create) // public
	// just for example code not deploy in production
	// examples.POST("/login", h.Login)       // public, hardcoded user
	// examples.GET("/me", h.Me, requireAuth) // needs a token
}
