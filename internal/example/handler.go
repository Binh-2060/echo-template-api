package example

import (
	"net/http"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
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

	ex, err := h.service.Create(c.Request().Context(), CreateInput{
		Name: req.Name,
		Tel:  req.Tel,
	})
	if err != nil {
		return httpx.NewError(http.StatusInternalServerError, httpx.CodeInternal, err.Error())
	}
	return httpx.Success(c, http.StatusCreated, toResponse(ex))
}
