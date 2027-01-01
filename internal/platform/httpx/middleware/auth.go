package middleware

import (
	"errors"
	"net/http"
	"strings"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

const userKey = "authUser"

// RequireAuth rejects requests without a valid "Authorization: Bearer <token>"
// header. Handlers behind it read the user with CurrentUser.
func RequireAuth(tokens *token.Manager) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			scheme, signed, _ := strings.Cut(c.Request().Header.Get(echo.HeaderAuthorization), " ")
			signed = strings.TrimSpace(signed)
			if !strings.EqualFold(scheme, "Bearer") || signed == "" {
				return unauthorized(c, "Missing bearer token")
			}

			user, err := tokens.Verify(signed)
			if errors.Is(err, token.ErrExpired) {
				return unauthorized(c, "Token expired")
			}
			if err != nil {
				return unauthorized(c, "Invalid token")
			}

			c.Set(userKey, user)
			SetClient(c, Client{ID: user.ID, Username: user.Username, Role: user.Role})
			return next(c)
		}
	}
}

// CurrentUser returns the signed-in user. ok is false when the route is not
// behind RequireAuth.
func CurrentUser(c *echo.Context) (user token.User, ok bool) {
	user, ok = c.Get(userKey).(token.User)
	return user, ok
}

func unauthorized(c *echo.Context, desc string) error {
	c.Response().Header().Set(echo.HeaderWWWAuthenticate, "Bearer")
	return httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, desc)
}
