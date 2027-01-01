package example

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
)

// Handler translates between HTTP and the example service.
type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

// Create handles POST /examples/new.
func (h *Handler) Create(c *echo.Context) error {
	var req CreateRequest
	var err error
	if err = httpx.ParseAndValidateBody(c, &req); err != nil {
		return httpx.NewError(http.StatusBadRequest, httpx.CodeInvalidRequest, err.Error())
	}

	ex, err := h.service.Create(c.Request().Context(), req.toInput())
	if err != nil {
		return err // ErrorHandler sends a 500 without the database details
	}
	return httpx.Success(c, http.StatusCreated, toResponse(ex))
}

// Login handles POST /examples/login.
func (h *Handler) Login(c *echo.Context) error {
	var req LoginRequest
	if err := httpx.ParseAndValidateBody(c, &req); err != nil {
		return err // already a 400 in the standard format
	}

	accessToken, expiresAt, err := h.service.Login(c.Request().Context(), req.toInput())
	if errors.Is(err, ErrWrongLogin) {
		return httpx.NewError(http.StatusUnauthorized, httpx.CodeUnauthorized, "Wrong username or password")
	}
	if err != nil {
		return err
	}
	return httpx.Success(c, http.StatusOK, LoginResponse{AccessToken: accessToken, ExpiresAt: expiresAt})
}

// Me handles GET /examples/me. It returns the user found in the token.
func (h *Handler) Me(c *echo.Context) error {
	user, ok := middleware.CurrentUser(c)
	if !ok {
		return errors.New("GET /examples/me is not behind RequireAuth") // a mistake in routes.go
	}
	return httpx.Success(c, http.StatusOK, toUserResponse(user))
}
