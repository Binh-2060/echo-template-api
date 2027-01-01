package logger

import (
	"context"
	"log/slog"

	"go.uber.org/zap"
)

type requestIDKey struct{}

// WithRequestID returns a context whose log lines carry the request ID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

// WithContext returns log with the request ID found in ctx, if there is one.
// Use it in services and repositories: logger.WithContext(ctx, s.log).Warn(...).
func WithContext(ctx context.Context, log *zap.Logger) *zap.Logger {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		return log.With(zap.String("request_id", id))
	}
	return log
}

// contextHandler adds the request ID found in the context to each log line.
type contextHandler struct{ slog.Handler }

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if id, ok := ctx.Value(requestIDKey{}).(string); ok {
		r = r.Clone() // the record may be shared with other handlers
		r.AddAttrs(slog.String("request_id", id))
	}
	return h.Handler.Handle(ctx, r)
}

// WithAttrs and WithGroup wrap the new handler again, so loggers made with
// slog.With keep the request ID.

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{h.Handler.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{h.Handler.WithGroup(name)}
}
