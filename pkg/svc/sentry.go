package svc

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/getsentry/sentry-go"
)

// setupSentry reports to Sentry when SENTRY_DSN is set. Errors reach it one
// way only: every slog record at Error level (panics, failed jobs, Internal
// RPC errors) becomes an event, so background workers are covered with no
// call sites of their own.
//
// Call it after the JSON handler is installed (SetupOTel does): wrapping
// slog's built-in default handler would loop through the log package.
func setupSentry() (flush func()) {
	dsn := os.Getenv("SENTRY_DSN")
	if dsn == "" {
		return func() {}
	}
	err := sentry.Init(sentry.ClientOptions{
		Dsn:         dsn,
		Environment: envOr("APP_ENV", "development"),
		Release:     os.Getenv("GIT_SHA"),
		ServerName:  os.Getenv("OTEL_SERVICE_NAME"),
	})
	if err != nil {
		// A bad DSN must not stop the service; say so loudly once.
		slog.Warn("sentry disabled", "err", err)
		return func() {}
	}
	slog.SetDefault(slog.New(sentryHandler{slog.Default().Handler()}))
	return func() { sentry.Flush(2 * time.Second) }
}

// sentryHandler forwards Error records to Sentry, then logs as usual.
type sentryHandler struct{ slog.Handler }

func (h sentryHandler) Handle(ctx context.Context, r slog.Record) error {
	if r.Level >= slog.LevelError {
		sentry.CaptureEvent(sentryEvent(r))
	}
	return h.Handler.Handle(ctx, r)
}

func (h sentryHandler) WithAttrs(as []slog.Attr) slog.Handler {
	return sentryHandler{h.Handler.WithAttrs(as)}
}

func (h sentryHandler) WithGroup(name string) slog.Handler {
	return sentryHandler{h.Handler.WithGroup(name)}
}

// sentryEvent groups by message (attrs vary per call) and carries the
// attrs as a "log" context.
func sentryEvent(r slog.Record) *sentry.Event {
	e := sentry.NewEvent()
	e.Level = sentry.LevelError
	e.Message = r.Message
	e.Timestamp = r.Time
	attrs := sentry.Context{}
	r.Attrs(func(a slog.Attr) bool {
		attrs[a.Key] = fmt.Sprint(a.Value.Any())
		return true
	})
	e.Contexts["log"] = attrs
	return e
}
