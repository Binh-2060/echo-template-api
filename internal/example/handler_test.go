package example_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/config"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx/middleware"
	"github.com/Binh-2060/echo-template-api/internal/platform/token"
)

// fakeStore and fakeTx let the routes run without a database.
type fakeStore struct{}

func (fakeStore) Create(_ context.Context, ex example.Example) (example.Example, error) {
	ex.ID = "1"
	return ex, nil
}

type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

// TestExampleRoutes runs the requests against the example routes.
func TestExampleRoutes(t *testing.T) {
	e := echo.New()
	e.HTTPErrorHandler = httpx.ErrorHandler

	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tokens := token.NewManager(config.JWT{PrivateKey: key, ExpiresIn: time.Hour})
	service := example.NewService(fakeTx{}, fakeStore{}, tokens, zap.NewNop())

	// Sign in first, so /me is tested with the token that login returns.
	signed, _, err := service.Login(t.Context(), example.LoginInput{Username: "demo", Password: "demo1234"})
	if err != nil {
		t.Fatal(err)
	}
	h := example.NewHandler(service)
	requireAuth := middleware.RequireAuth(tokens)
	v1 := e.Group("/api/v1")
	example.SetExampleRoutes(v1, h, requireAuth)
	// The API does not serve these two, because their user is hardcoded. Mount them here to test them.
	v1.POST("/examples/login", h.Login)
	v1.GET("/examples/me", h.Me, requireAuth)

	steps := []struct {
		name, method, path, body string
		token                    string
		wantCode                 int
		wantBody                 string
	}{
		{"create", "POST", "/api/v1/examples/new", `{"name":"First","tel":"02012345678"}`, "", http.StatusCreated, `"respData":{"id":"1","name":"First","tel":"02012345678"}`},
		{"missing name", "POST", "/api/v1/examples/new", `{"tel":"02012345678"}`, "", http.StatusBadRequest, `"respDesc":"Field 'name' | Needs to pass 'required' validation"`},
		{"missing tel", "POST", "/api/v1/examples/new", `{"name":"First"}`, "", http.StatusBadRequest, `"respDesc":"Field 'tel' | Needs to pass 'required' validation"`},
		{"blank name", "POST", "/api/v1/examples/new", `{"name":"   ","tel":"02012345678"}`, "", http.StatusBadRequest, `"respDesc":"Field 'name' | Needs to pass 'notblank' validation"`},
		{"login", "POST", "/api/v1/examples/login", `{"username":"demo","password":"demo1234"}`, "", http.StatusOK, `"respData":{"accessToken":"ey`},
		{"login wrong password", "POST", "/api/v1/examples/login", `{"username":"demo","password":"nope"}`, "", http.StatusUnauthorized, `"respDesc":"Wrong username or password"`},
		{"login wrong username", "POST", "/api/v1/examples/login", `{"username":"nope","password":"demo1234"}`, "", http.StatusUnauthorized, `"respDesc":"Wrong username or password"`},
		{"login no password", "POST", "/api/v1/examples/login", `{"username":"demo"}`, "", http.StatusBadRequest, `"respDesc":"Field 'password' | Needs to pass 'required' validation"`},
		{"me", "GET", "/api/v1/examples/me", "", signed, http.StatusOK, `"respData":{"id":"1","username":"demo","role":"USER"}`},
		{"me without token", "GET", "/api/v1/examples/me", "", "", http.StatusUnauthorized, `"respDesc":"Missing bearer token"`},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			req := httptest.NewRequest(s.method, s.path, strings.NewReader(s.body))
			req.Header.Set("Content-Type", "application/json")
			if s.token != "" {
				req.Header.Set("Authorization", "Bearer "+s.token)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != s.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, s.wantCode)
			}
			if !strings.Contains(rec.Body.String(), s.wantBody) {
				t.Errorf("body = %s, want it to contain %s", rec.Body, s.wantBody)
			}
		})
	}
}
