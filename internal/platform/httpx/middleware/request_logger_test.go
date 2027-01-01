package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

// send runs one request through an echo handler that returns the request body,
// and returns the single log entry and the response.
func send(t *testing.T, target, body string) (observer.LoggedEntry, *httptest.ResponseRecorder) {
	t.Helper()
	core, logs := observer.New(zapcore.DebugLevel)
	e := echo.New()
	SetRequestId(e)
	SetRequestLogger(e, zap.New(core))
	SetRecover(e)
	e.POST("/echo", func(c *echo.Context) error {
		b, err := io.ReadAll(c.Request().Body)
		if err != nil {
			return err
		}
		return c.Blob(http.StatusOK, "application/json", b)
	})
	e.POST("/bad", func(c *echo.Context) error { return echo.NewHTTPError(http.StatusBadRequest, "nope") })
	e.POST("/panic", func(c *echo.Context) error { panic("boom") })

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, target, strings.NewReader(body)))
	if logs.Len() != 1 {
		t.Fatalf("got %d log entries, want 1", logs.Len())
	}
	return logs.All()[0], rec
}

func asJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// unescape undoes the HTML escaping of json.Marshal.
func unescape(s string) string {
	return strings.NewReplacer(`\u003c`, "<", `\u003e`, ">").Replace(s)
}

func TestRequestLoggerClient(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	e := echo.New()
	SetRequestLogger(e, zap.New(core))
	e.GET("/me", func(c *echo.Context) error {
		SetClient(c, Client{ID: "7", Username: "ATP-01", Role: "AGENCY", Status: 1})
		return c.NoContent(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer abc")
	req.Header.Set("X-Device-Id", "d1")
	req.Header.Set("X-Is-Physical-Device", "true")
	e.ServeHTTP(httptest.NewRecorder(), req)

	fields := logs.All()[0].ContextMap()
	for key, want := range map[string]any{
		"client_id": "7", "client_username": "ATP-01", "client_role": "AGENCY", "client_status": int64(1),
		"client_device_id": "d1", "client_is_physical_device": true, "authorization": "<hidden>",
		"http_request_body": "-", "http_response_body": "-", "error": "-",
	} {
		if fields[key] != want {
			t.Errorf("%s = %v, want %v", key, fields[key], want)
		}
	}
}

func TestRequestLoggerHidesSecrets(t *testing.T) {
	const body = `{"id":12345678901234567890,"items":[{"access_token":"t"}],"password":"p","phone_number":"020","shipping":"x"}`
	const want = `{"id":12345678901234567890,"items":[{"access_token":"<hidden>"}],"password":"<hidden>","phone_number":"<hidden>","shipping":"x"}`

	entry, rec := send(t, "/echo?page=1&token=abc", body)
	if rec.Body.String() != body {
		t.Errorf("client got a changed body: %s", rec.Body)
	}
	fields := entry.ContextMap()
	for _, key := range []string{"http_request_body", "http_response_body"} {
		if got := unescape(asJSON(t, fields[key])); got != want {
			t.Errorf("%s = %s", key, got)
		}
	}
	if got := fields["query_param"]; got != "page=1&token=<hidden>" {
		t.Errorf("query_param = %v", got)
	}
	if got := fields["request_body_size_bytes"]; got != int64(len(body)) {
		t.Errorf("request_body_size_bytes = %v", got)
	}
	if fields["request_id"] == "" || fields["request_id"] != rec.Header().Get(echo.HeaderXRequestID) {
		t.Errorf("request_id = %v", fields["request_id"])
	}
}

func TestRequestLoggerOmitsBodies(t *testing.T) {
	large := `"` + strings.Repeat("a", 2*maxLoggedBody) + `"`
	for _, tt := range []struct{ name, body, want string }{
		{"large", large, "[omitted: over 65536 bytes]"},
		{"not JSON", "password=p", "[omitted: not JSON]"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entry, rec := send(t, "/echo", tt.body)
			if rec.Body.String() != tt.body {
				t.Error("client got a changed body")
			}
			if got := entry.ContextMap()["http_request_body"]; got != tt.want {
				t.Errorf("http_request_body = %v", got)
			}
		})
	}
}

// Every request is logged at info level; the status field tells errors apart.
func TestRequestLoggerStatus(t *testing.T) {
	for _, tt := range []struct {
		path   string
		status int64
	}{
		{"/echo", 200},
		{"/bad", 400},
		{"/panic", 500},
	} {
		entry, _ := send(t, tt.path, `{}`)
		fields := entry.ContextMap()
		if entry.Level != zapcore.InfoLevel || fields["http_response_status"] != tt.status {
			t.Errorf("%s: got %s %v", tt.path, entry.Level, fields["http_response_status"])
		}
		if got := fields["http_response_body"]; got == nil || got == "-" {
			t.Errorf("%s: response body not logged", tt.path)
		}
	}
}

func TestIsSensitive(t *testing.T) {
	for _, key := range []string{
		"apiKey", "api_key", "X-API-Key", "token", "accessToken", "refresh_token", "password",
		"newPassword", "client_secret", "Authorization", "otp", "pin", "tel", "phone_number",
		"privateKey", "credentials", "sessionId", "cookie", "jwt",
	} {
		if !isSensitive(key) {
			t.Errorf("%s is not hidden", key)
		}
	}
	for _, key := range []string{"name", "id", "shipping", "status", "hotel", "key"} {
		if isSensitive(key) {
			t.Errorf("%s is hidden", key)
		}
	}
}
