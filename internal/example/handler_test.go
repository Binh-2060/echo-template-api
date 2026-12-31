package example_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/Binh-2060/echo-template-api/internal/example"
	"github.com/Binh-2060/echo-template-api/internal/platform/httpx"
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
	service := example.NewService(fakeTx{}, fakeStore{})
	example.SetExampleRoutes(e.Group("/api/v1"), example.NewHandler(service))

	steps := []struct {
		name, method, path, body string
		wantCode                 int
		wantBody                 string
	}{
		{"create", "POST", "/api/v1/examples/new", `{"name":"First","tel":"02012345678"}`, http.StatusCreated, `"respData":{"id":"1","name":"First","tel":"02012345678"}`},
		{"missing name", "POST", "/api/v1/examples/new", `{"tel":"02012345678"}`, http.StatusBadRequest, `"respDesc":"Field 'name' | Needs to pass 'required' validation"`},
		{"missing tel", "POST", "/api/v1/examples/new", `{"name":"First"}`, http.StatusBadRequest, `"respDesc":"Field 'tel' | Needs to pass 'required' validation"`},
		{"blank name", "POST", "/api/v1/examples/new", `{"name":"   ","tel":"02012345678"}`, http.StatusBadRequest, `"respDesc":"Field 'name' | Needs to pass 'notblank' validation"`},
	}

	for _, s := range steps {
		t.Run(s.name, func(t *testing.T) {
			req := httptest.NewRequest(s.method, s.path, strings.NewReader(s.body))
			req.Header.Set("Content-Type", "application/json")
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
