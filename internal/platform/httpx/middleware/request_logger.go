package middleware

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	"go.uber.org/zap"
)

const (
	maxLoggedBody = 64 << 10 // larger bodies are not logged
	hidden        = "<hidden>"
	none          = "-" // no body or no error
	logFieldsKey  = "requestLogFields"
	clientKey     = "requestLogClient"
)

// Request headers that describe the client device. Change them to the names
// your apps send.
const (
	headerDeviceID         = "x-device-id"
	headerDeviceSystem     = "x-device-system"
	headerAppVersion       = "x-app-version"
	headerDeviceInfo       = "x-device-info"
	headerIsPhysicalDevice = "x-is-physical-device"
	headerChannel          = "x-channel"
	headerLat              = "x-lat"
	headerLng              = "x-lng"
)

// Client is the signed-in user shown in the request log.
type Client struct {
	ID       string
	Username string
	Role     string
	Status   int
}

// SetClient adds the signed-in user to the request log. Call it from the
// authentication middleware once the user is known.
func SetClient(c *echo.Context, client Client) {
	c.Set(clientKey, client)
}

// SetRequestLogger logs one line per request, with the JSON request and
// response bodies. Sensitive fields are hidden.
// Register it after SetRequestId and before SetRecover.
func SetRequestLogger(e *echo.Echo, log *zap.Logger) {
	// Outside the request logger, so it also captures error responses, which
	// the request logger writes through the global error handler.
	e.Use(middleware.BodyDumpWithConfig(middleware.BodyDumpConfig{
		MaxRequestBytes:  maxLoggedBody + 1, // one extra byte shows the body is too large
		MaxResponseBytes: maxLoggedBody + 1,
		Handler: func(c *echo.Context, reqBody, resBody []byte, _ error) {
			if v, ok := c.Get(logFieldsKey).(middleware.RequestLoggerValues); ok {
				writeRequestLog(c, log, v, reqBody, resBody)
			}
		},
	}))

	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogLatency:      true,
		LogRemoteIP:     true,
		LogMethod:       true,
		LogURIPath:      true,
		LogRequestID:    true,
		LogUserAgent:    true,
		LogStatus:       true,
		LogResponseSize: true,
		HandleError:     true, // write the error response now, so the logged status is the real one
		LogValuesFunc: func(c *echo.Context, v middleware.RequestLoggerValues) error {
			c.Set(logFieldsKey, v) // logged above, together with the bodies
			return nil
		},
	}))
}

func writeRequestLog(c *echo.Context, log *zap.Logger, v middleware.RequestLoggerValues, reqBody, resBody []byte) {

	req := c.Request()
	header := req.Header
	client, _ := c.Get(clientKey).(Client)
	isPhysical, _ := strconv.ParseBool(header.Get(headerIsPhysicalDevice))
	authorization := ""
	if header.Get(echo.HeaderAuthorization) != "" {
		authorization = hidden
	}
	errText := none
	if v.Error != nil {
		errText = v.Error.Error()
	}

	fields := []zap.Field{
		zap.Int("http_response_status", v.Status),
		zap.String("client_user_agent", v.UserAgent),
		zap.String("client_device_id", header.Get(headerDeviceID)),
		zap.String("client_device_system", header.Get(headerDeviceSystem)),
		zap.String("client_app_version", header.Get(headerAppVersion)),
		zap.String("client_device_info", header.Get(headerDeviceInfo)),
		zap.Bool("client_is_physical_device", isPhysical),
		zap.String("client_channel", header.Get(headerChannel)),
		zap.String("client_lat", header.Get(headerLat)),
		zap.String("client_lng", header.Get(headerLng)),
		zap.String("authorization", authorization),
		zap.String("method", v.Method),
		zap.String("latency", v.Latency.String()),
		zap.Float64("latency_ms", math.Round(float64(v.Latency)/float64(time.Microsecond))/1000),
		zap.String("client_ip", v.RemoteIP),
		zap.String("path", v.URIPath),
		zap.String("query_param", hideQuery(req.URL.RawQuery)),
		zap.String("client_id", client.ID),
		zap.String("client_username", client.Username),
		zap.String("client_role", client.Role),
		zap.Int("client_status", client.Status),
		zap.String("request_id", v.RequestID),
		zap.Int64("request_body_size_bytes", max(req.ContentLength, 0)), // -1 means unknown
		zap.Int64("response_body_size_bytes", v.ResponseSize),
		bodyField("http_request_body", reqBody),
		bodyField("http_response_body", resBody),
		zap.String("error", errText),
	}
	log.Log(zap.InfoLevel, "receive_requested", fields...)
}

// bodyField returns a JSON body with sensitive values hidden. Secrets in other
// bodies cannot be found reliably, so only a note is logged for them.
func bodyField(key string, body []byte) zap.Field {
	switch {
	case len(body) == 0:
		return zap.String(key, none)
	case len(body) > maxLoggedBody:
		return zap.String(key, fmt.Sprintf("[omitted: over %d bytes]", maxLoggedBody))
	case !json.Valid(body):
		return zap.String(key, "[omitted: not JSON]")
	}

	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber() // keep large numbers exact
	var v any
	if err := dec.Decode(&v); err != nil {
		return zap.String(key, "[omitted: not JSON]")
	}
	return zap.Any(key, hide(v))
}

// hide replaces the values of sensitive keys, at any depth.
func hide(v any) any {
	switch v := v.(type) {
	case map[string]any:
		for k, child := range v {
			if isSensitive(k) {
				v[k] = hidden
			} else {
				v[k] = hide(child)
			}
		}
	case []any:
		for i, child := range v {
			v[i] = hide(child)
		}
	}
	return v
}

// hideQuery replaces the values of sensitive query parameters.
func hideQuery(rawQuery string) string {
	pairs := strings.Split(rawQuery, "&")
	for i, pair := range pairs {
		rawKey, _, hasValue := strings.Cut(pair, "=")
		key, err := url.QueryUnescape(rawKey)
		if hasValue && (err != nil || isSensitive(key)) {
			pairs[i] = rawKey + "=" + hidden
		}
	}
	return strings.Join(pairs, "&")
}

// keyNormalizer is created once because building a replacer for every key is
// slow. It is safe for concurrent use.
var keyNormalizer = strings.NewReplacer("_", "", "-", "")

// isSensitive reports whether a JSON key or query parameter must be hidden.
// Add your own names here, in lowercase and without _ or -.
func isSensitive(key string) bool {
	key = keyNormalizer.Replace(strings.ToLower(key))
	switch key {
	case "pin", "otp", "cvv", "cvc", "tel", "jwt": // too short to match inside other words
		return true
	}
	for _, s := range []string{
		"password", "passwd", "secret", "token", "authorization", "apikey", "privatekey", "credential",
		"sessionid", "cookie", "cardnumber", "phone", "mobile",
	} {
		if strings.Contains(key, s) {
			return true
		}
	}
	return false
}
