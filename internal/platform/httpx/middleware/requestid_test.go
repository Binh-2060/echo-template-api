package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/Binh-2060/echo-template-api/internal/platform/logger"
)

// A line logged by a service, the request log and the response header must all
// have the same request ID.
func TestRequestIDInServiceLog(t *testing.T) {
	for _, tt := range []struct{ name, sent string }{
		{"generated", ""},
		{"sent by client", "client-id-1"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			log := zap.New(core)
			slogger := logger.Slog(log)
			service := func(ctx context.Context) { // only gets a context, like a real service
				slogger.DebugContext(ctx, "from service")
				slogger.With("feature", "example").DebugContext(ctx, "from service with attrs")
				logger.WithContext(ctx, log).Debug("from service with zap")
			}

			e := echo.New()
			SetRequestId(e)
			SetRequestLogger(e, log)
			e.GET("/", func(c *echo.Context) error {
				service(c.Request().Context())
				return c.NoContent(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.sent != "" {
				req.Header.Set(echo.HeaderXRequestID, tt.sent)
			}
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			want := rec.Header().Get(echo.HeaderXRequestID)
			if want == "" || (tt.sent != "" && want != tt.sent) {
				t.Fatalf("response request ID = %q, sent %q", want, tt.sent)
			}
			if logs.Len() != 4 {
				t.Fatalf("got %d log entries, want 4", logs.Len())
			}
			for _, entry := range logs.All() {
				if got := entry.ContextMap()["request_id"]; got != want {
					t.Errorf("%s: request_id = %v, want %s", entry.Message, got, want)
				}
			}
		})
	}
}

func TestNoRequestIDOutsideRequest(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	logger.Slog(zap.New(core)).InfoContext(context.Background(), "startup")
	logger.WithContext(context.Background(), zap.New(core)).Info("startup with zap")
	for _, entry := range logs.All() {
		if _, ok := entry.ContextMap()["request_id"]; ok {
			t.Errorf("%s: request_id logged outside a request", entry.Message)
		}
	}
}
