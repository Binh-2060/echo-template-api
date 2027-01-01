package middleware

import (
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

func TestRequireAuth(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	create := func(expiresIn time.Duration) (*token.Manager, string) {
		t.Helper()
		m := token.NewManager(config.JWT{PrivateKey: key, ExpiresIn: expiresIn})
		signed, _, err := m.Create(token.User{ID: "7", Username: "ATP-01", Role: "AGENCY"})
		if err != nil {
			t.Fatal(err)
		}
		return m, signed
	}
	tokens, valid := create(time.Hour)
	_, expired := create(-time.Hour)

	core, logs := observer.New(zap.InfoLevel)
	e := echo.New()
	e.HTTPErrorHandler = httpx.ErrorHandler
	SetRequestLogger(e, zap.New(core))

	// Public and private routes share a prefix, as in app/router.go.
	whoami := func(c *echo.Context) error {
		user, ok := CurrentUser(c)
		if !ok {
			return c.String(http.StatusOK, "nobody")
		}
		return c.String(http.StatusOK, user.ID+" "+user.Username+" "+user.Role)
	}
	v1 := e.Group("/api/v1")
	v1.GET("/public", whoami)
	v1.Group("", RequireAuth(tokens)).GET("/private", whoami)

	tests := []struct {
		name, path, header string
		wantStatus         int
		wantBody           string
		wantClient         string // client_id in the request log
	}{
		{"valid", "/private", "Bearer " + valid, 200, "7 ATP-01 AGENCY", "7"},
		{"lowercase scheme", "/private", "bearer " + valid, 200, "7 ATP-01 AGENCY", "7"},
		{"no header", "/private", "", 401, `"respDesc":"Missing bearer token"`, ""},
		{"no token", "/private", "Bearer ", 401, `"respDesc":"Missing bearer token"`, ""},
		{"other scheme", "/private", "Basic " + valid, 401, `"respDesc":"Missing bearer token"`, ""},
		{"expired", "/private", "Bearer " + expired, 401, `"respDesc":"Token expired"`, ""},
		{"changed", "/private", "Bearer x" + valid, 401, `"respDesc":"Invalid token"`, ""},
		{"public route", "/public", "", 200, "nobody", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1"+tt.path, nil)
			if tt.header != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.header)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus || !strings.Contains(rec.Body.String(), tt.wantBody) {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if got := rec.Header().Get(echo.HeaderWWWAuthenticate); (got == "Bearer") != (tt.wantStatus == 401) {
				t.Errorf("WWW-Authenticate = %q", got)
			}
			entries := logs.TakeAll()
			if len(entries) != 1 || entries[0].ContextMap()["client_id"] != tt.wantClient {
				t.Errorf("log = %+v, want client_id %q", entries, tt.wantClient)
			}
		})
	}
}
