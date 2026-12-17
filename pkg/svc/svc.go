// Package svc is the shared process runtime of every Go service: gRPC
// server with deadlines and auth, /healthz + /readyz, OpenTelemetry, and
// graceful shutdown. It exists because 14 services would otherwise copy it.
package svc

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"sync/atomic"
	"syscall"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"

	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// DefaultTimeout bounds calls whose client set no deadline (spec §4: every
// gRPC call has one). ponytail: one value for all methods — add per-method
// overrides if a slow admin RPC ever needs more.
const DefaultTimeout = 10 * time.Second

// Service holds what main wires together.
type Service struct {
	Name  string
	GRPC  *grpc.Server
	Ready atomic.Bool
	// HTTP is served next to /healthz and /readyz on HTTP_ADDR, for the few
	// endpoints that can't be gRPC (payment webhooks).
	HTTP *http.ServeMux
	hc   *health.Server
}

// New builds the gRPC server with the standard interceptors.
func New(name string) *Service {
	s := &Service{Name: name, HTTP: http.NewServeMux(), hc: health.NewServer()}
	s.GRPC = grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.ChainUnaryInterceptor(recoverer, internal, deadline, auth.UnaryInterceptor),
	)
	healthpb.RegisterHealthServer(s.GRPC, s.hc)
	reflection.Register(s.GRPC)
	return s
}

func deadline(ctx context.Context, req any, _ *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	if _, ok := ctx.Deadline(); !ok {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, DefaultTimeout)
		defer cancel()
	}
	return h(ctx, req)
}

// recoverer turns a panic into Internal instead of killing the process and
// every in-flight request with it.
func recoverer(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (resp any, err error) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic", "method", info.FullMethod, "panic", r, "stack", string(debug.Stack()))
			err = status.Error(codes.Internal, "internal error")
		}
	}()
	return h(ctx, req)
}

// internal logs server-side failures (Internal, Unknown, DataLoss) at
// Error, which also sends them to Sentry. Client mistakes are not logged.
func internal(ctx context.Context, req any, info *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	resp, err := h(ctx, req)
	switch status.Code(err) {
	case codes.Internal, codes.Unknown, codes.DataLoss:
		slog.ErrorContext(ctx, "rpc failed", "method", info.FullMethod, "err", err)
	}
	return resp, err
}

// Run serves gRPC on GRPC_ADDR (default :9000) and health on HTTP_ADDR
// (default :8080) until SIGINT/SIGTERM, then drains. background funcs (outbox
// relays, consumers, schedulers) run until the context is cancelled.
func (s *Service) Run(ctx context.Context, background ...func(context.Context) error) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()

	grpcAddr := envOr("GRPC_ADDR", ":9000")
	httpAddr := envOr("HTTP_ADDR", ":8080")
	lis, err := net.Listen("tcp", grpcAddr)
	if err != nil {
		return err
	}
	mux := s.HTTP
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("ok")) })
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.Ready.Load() {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte("ready"))
	})
	hs := &http.Server{Addr: httpAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}

	errc := make(chan error, 2+len(background))
	go func() { errc <- s.GRPC.Serve(lis) }()
	go func() {
		if err := hs.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
	}()
	for _, b := range background {
		go func() {
			if err := b(ctx); err != nil && !errors.Is(err, context.Canceled) {
				errc <- err
			}
		}()
	}
	s.Ready.Store(true)
	s.hc.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)
	slog.Info("service started", "name", s.Name, "grpc", grpcAddr, "http", httpAddr)

	select {
	case <-ctx.Done():
	case err = <-errc:
		slog.Error("service failed", "err", err)
	}
	s.Ready.Store(false)
	s.hc.Shutdown()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = hs.Shutdown(shutdownCtx)
	done := make(chan struct{})
	go func() { s.GRPC.GracefulStop(); close(done) }()
	select {
	case <-done:
	case <-shutdownCtx.Done():
		s.GRPC.Stop()
	}
	return err
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
