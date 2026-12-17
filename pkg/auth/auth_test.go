package auth

import (
	"context"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func run(t *testing.T, md metadata.MD) (Claims, bool, error) {
	t.Helper()
	var got Claims
	var ok bool
	ctx := metadata.NewIncomingContext(context.Background(), md)
	_, err := UnaryInterceptor(ctx, nil, &grpc.UnaryServerInfo{}, func(ctx context.Context, _ any) (any, error) {
		got, ok = FromContext(ctx)
		return nil, nil
	})
	return got, ok, err
}

func TestInterceptorRoundTrip(t *testing.T) {
	want := Claims{Sub: "u1", Email: "a@b.id", EmailVerified: true}
	got, ok, err := run(t, metadata.Pairs(Header, Encode(want)))
	if err != nil || !ok || got != want {
		t.Fatalf("got %+v ok=%v err=%v", got, ok, err)
	}
}

func TestInterceptorAnonymous(t *testing.T) {
	_, ok, err := run(t, metadata.MD{})
	if err != nil || ok {
		t.Fatalf("anonymous call: ok=%v err=%v", ok, err)
	}
	if _, err := Require(context.Background()); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("Require without claims = %v", err)
	}
}

func TestInterceptorRejectsGarbage(t *testing.T) {
	_, _, err := run(t, metadata.Pairs(Header, "!!not-base64!!"))
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("want Unauthenticated, got %v", err)
	}
}
