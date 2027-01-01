// Package logger builds the application's Zap logger.
package logger

import (
	"fmt"
	"log/slog"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/exp/zapslog"
	"go.uber.org/zap/zapcore"

	"github.com/Binh-2060/echo-template-api/internal/platform/config"
)

// New returns a logger that writes JSON to stdout.
func New(cfg config.Log) (*zap.Logger, error) {
	level, err := zap.ParseAtomicLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("LOG_LEVEL: %w", err)
	}

	zc := zap.NewProductionConfig()
	zc.Level = level
	zc.OutputPaths = []string{"stdout"}
	zc.Sampling = nil       // sampling would drop request logs under load
	zc.DisableCaller = true // always the same line for request logs
	zc.DisableStacktrace = true
	zc.EncoderConfig.TimeKey = "timestamp"
	zc.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		zapcore.RFC3339TimeEncoder(t.UTC(), enc)
	}
	zc.EncoderConfig.EncodeDuration = zapcore.StringDurationEncoder

	log, err := zc.Build()
	if err != nil {
		return nil, fmt.Errorf("build logger: %w", err)
	}
	return log.With(zap.String("service_name", cfg.ServiceName)), nil
}

// Slog returns a slog.Logger that writes through log. Echo and the standard
// library log with slog, so this keeps all output in one format.
// Lines logged with a request's context, as in slog.DebugContext(ctx, ...),
// also get its request_id.
func Slog(log *zap.Logger) *slog.Logger {
	const never = slog.Level(100) // above every real level: no stack traces
	return slog.New(contextHandler{zapslog.NewHandler(log.Core(), zapslog.AddStacktraceAt(never))})
}
