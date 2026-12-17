package svc

import (
	"context"
	"log/slog"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// SetupOTel exports traces and metrics over OTLP when
// OTEL_EXPORTER_OTLP_ENDPOINT is set (the exporters read the standard OTEL_*
// variables themselves, incl. OTEL_SERVICE_NAME). Telemetry is optional:
// without the endpoint the service runs with no-op providers. It also
// turns on Sentry when SENTRY_DSN is set (sentry.go).
func SetupOTel(ctx context.Context) (shutdown func(context.Context) error) {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	flush := setupSentry()
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}))
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func(context.Context) error { flush(); return nil }
	}
	te, err := otlptracegrpc.New(ctx)
	if err != nil {
		slog.Warn("otel traces disabled", "err", err)
		return func(context.Context) error { flush(); return nil }
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(te))
	otel.SetTracerProvider(tp)
	me, err := otlpmetricgrpc.New(ctx)
	if err != nil {
		slog.Warn("otel metrics disabled", "err", err)
		return func(ctx context.Context) error { flush(); return tp.Shutdown(ctx) }
	}
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(sdkmetric.NewPeriodicReader(me)))
	otel.SetMeterProvider(mp)
	return func(ctx context.Context) error {
		flush()
		_ = mp.Shutdown(ctx)
		return tp.Shutdown(ctx)
	}
}
