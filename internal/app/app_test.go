package app

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/platform/cache"
	"github.com/Binh-2060/echo-template-api/internal/platform/config"
	"github.com/Binh-2060/echo-template-api/internal/platform/database"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// TestResponseFormat checks that every kind of response has the same shape.
func TestResponseFormat(t *testing.T) {
	// Arrange: one app shared by all cases.
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tokens := token.NewManager(config.JWT{PrivateKey: key, ExpiresIn: time.Hour})
	e := New(database.NewDB(nil), cache.New(nil), tokens, zap.NewNop()) // no request here reaches the database or Redis
	e.GET("/private", func(c *echo.Context) error { return httpx.Success(c, http.StatusOK, nil) }, middleware.RequireAuth(tokens))
	e.GET("/ok", func(c *echo.Context) error { return httpx.Success(c, http.StatusOK, map[string]string{"id": "1"}) })
	e.GET("/fail", func(c *echo.Context) error { return errors.New("secret detail") })
	e.GET("/panic", func(c *echo.Context) error { panic("secret detail") })

	tests := []struct {
		name, method, path, body     string
		wantStatus                   int
		wantCode, wantDesc, wantData string
	}{
		{"success", "GET", "/ok", "", 200, "00", "Success", `{"id":"1"}`},
		{"validation error", "POST", "/api/v1/examples/new", `{"tel":"02012345678"}`, 400, "01", "Field 'name' | Needs to pass 'required' validation", `null`},
		{"blank name", "POST", "/api/v1/examples/new", `{"name":"   ","tel":"02012345678"}`, 400, "01", "Field 'name' | Needs to pass 'notblank' validation", `null`},
		{"bad JSON", "POST", "/api/v1/examples/new", `{`, 400, "01", "bad request can not binding", `null`},
		{"no token", "GET", "/private", "", 401, "02", "Missing bearer token", `null`},
		{"unknown route", "GET", "/nope", "", 404, "04", "Not Found", `null`},
		{"wrong method", "DELETE", "/api/v1/examples/new", "", 405, "01", "Method Not Allowed", `null`},
		{"unknown error", "GET", "/fail", "", 500, "99", "Internal Server Error", `null`},
		{"panic", "GET", "/panic", "", 500, "99", "Internal Server Error", `null`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Arrange
			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			// Act
			e.ServeHTTP(rec, req)

			// Assert
			var res struct {
				httpx.Response
				RespData json.RawMessage `json:"respData"` // raw, to tell null from a missing field
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
				t.Fatalf("body %q: %v", rec.Body, err)
			}
			if rec.Code != tt.wantStatus || res.RespCode != tt.wantCode ||
				res.RespDesc != tt.wantDesc || string(res.RespData) != tt.wantData {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if res.RespID == "" || res.RespID != rec.Header().Get(echo.HeaderXRequestID) {
				t.Errorf("respId = %q, want the X-Request-Id header", res.RespID)
			}
		})
	}

	t.Run("HEAD error has no body", func(t *testing.T) {
		// Arrange
		req := httptest.NewRequest(http.MethodHead, "/nope", nil)
		rec := httptest.NewRecorder()

		// Act
		e.ServeHTTP(rec, req)

		// Assert
		if rec.Code != 404 || rec.Body.Len() != 0 {
			t.Errorf("got %d %q", rec.Code, rec.Body)
		}
	})
}
