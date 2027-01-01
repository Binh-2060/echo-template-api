package httpx

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
)

// Values of respCode.
const (
	CodeSuccess        = "00"
	CodeInvalidRequest = "01"
	CodeUnauthorized   = "02"
	CodeNotFound       = "04"
	CodeInternal       = "99"
)

// Response is the JSON body of every API response, success or error.
// RespData is null in every error, so clients can check for it.
type Response struct {
	RespCode string `json:"respCode"`
	RespData any    `json:"respData"`
	RespDesc string `json:"respDesc"`
	RespID   string `json:"respId"`
}

// Success writes data in the standard format. Nil data is sent as null.
func Success(c *echo.Context, status int, data any) error {
	return write(c, status, CodeSuccess, "Success", data)
}

// Error is an error whose status, code and description are safe to show clients.
type Error struct {
	Status int
	Code   string
	Desc   string
}

func NewError(status int, code, desc string) *Error {
	return &Error{Status: status, Code: code, Desc: desc}
}

func (e *Error) Error() string { return e.Desc }

// StatusCode lets Echo and its request logger see the HTTP status.
func (e *Error) StatusCode() int { return e.Status }

// ErrorHandler writes every error returned by a handler, middleware or the
// router in the standard format. Details of unknown errors are never sent.
func ErrorHandler(c *echo.Context, err error) {
	if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
		return // a response was already sent
	}

	e := toError(err)

	var writeErr error
	if c.Request().Method == http.MethodHead {
		writeErr = c.NoContent(e.Status)
	} else {
		writeErr = write(c, e.Status, e.Code, e.Desc, nil)
	}
	if writeErr != nil {
		c.Logger().Error("failed to send error response", "error", writeErr)
	}
}

func toError(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}

	// Echo's own errors: unknown route, bad JSON, method not allowed, ...
	status := http.StatusInternalServerError
	var sc echo.HTTPStatusCoder
	if errors.As(err, &sc) && sc.StatusCode() != 0 {
		status = sc.StatusCode()
	}

	desc := http.StatusText(status)
	var he *echo.HTTPError
	if status < http.StatusInternalServerError && errors.As(err, &he) && he.Message != "" {
		desc = he.Message
	}
	return NewError(status, codeFor(status), desc)
}

func codeFor(status int) string {
	switch {
	case status == http.StatusUnauthorized:
		return CodeUnauthorized
	case status == http.StatusNotFound:
		return CodeNotFound
	case status >= http.StatusInternalServerError:
		return CodeInternal
	default:
		return CodeInvalidRequest
	}
}

func write(c *echo.Context, status int, code, desc string, data any) error {
	return c.JSON(status, Response{
		RespCode: code,
		RespData: data,
		RespDesc: desc,
		RespID:   c.Response().Header().Get(echo.HeaderXRequestID),
	})
}
