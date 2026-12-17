package svc

import (
	"context"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/UnknowUser0/golan-event/pkg/auth"
)

// CallTimeout is the deadline for service-to-service calls that have none
// yet (spec §4). Calls made inside a request inherit the shorter request deadline.
const CallTimeout = 3 * time.Second

// Dial connects to another service (addr like "user-svc:9000"). Every call
// carries the caller's identity and a deadline, and retries are left to the
// caller: most writes here are not idempotent.
//
// ponytail: plaintext inside the cluster network — add mTLS (or a mesh)
// before running services on hosts that share a network with anything else.
func Dial(addr string) (*grpc.ClientConn, error) {
	return grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithStatsHandler(otelgrpc.NewClientHandler()),
		grpc.WithChainUnaryInterceptor(func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
			if _, ok := ctx.Deadline(); !ok {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, CallTimeout)
				defer cancel()
			}
			return invoker(auth.Forward(ctx), method, req, reply, cc, opts...)
		}),
	)
}
