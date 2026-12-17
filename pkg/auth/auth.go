// Package auth reads the caller identity that Envoy verified.
//
// Envoy validates the Logto JWT (signature, issuer, audience, expiry) and
// forwards the verified payload in x-jwt-payload; Envoy also strips any
// client-sent copy first (deploy/envoy). Services are only reachable from
// Envoy and each other, so they trust this header instead of re-validating.
package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// Header is the metadata key Envoy's jwt_authn filter writes.
const Header = "x-jwt-payload"

// Claims are the token fields services use. Email fields come from the
// Logto custom access-token claims set up by the bootstrap job (ADR 0005).
type Claims struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

type ctxKey struct{}

// FromContext returns the caller's claims, if the request carried a token.
func FromContext(ctx context.Context) (Claims, bool) {
	c, ok := ctx.Value(ctxKey{}).(Claims)
	return c, ok
}

// Require returns the caller's claims or Unauthenticated.
func Require(ctx context.Context) (Claims, error) {
	c, ok := FromContext(ctx)
	if !ok || c.Sub == "" {
		return Claims{}, status.Error(codes.Unauthenticated, "login required")
	}
	return c, nil
}

// WithClaims is for tests and internal jobs that act as a known user.
func WithClaims(ctx context.Context, c Claims) context.Context {
	return context.WithValue(ctx, ctxKey{}, c)
}

// Encode produces the header value for c (base64url JSON, as Envoy sends it).
func Encode(c Claims) string {
	b, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(b)
}

// Forward copies the caller's identity onto an outgoing gRPC context so the
// next service sees the same user.
func Forward(ctx context.Context) context.Context {
	c, ok := FromContext(ctx)
	if !ok {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, Header, Encode(c))
}

func decode(v string) (Claims, error) {
	// Envoy emits base64url without padding; tolerate padding anyway.
	b, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(v, "="))
	if err != nil {
		return Claims{}, err
	}
	var c Claims
	err = json.Unmarshal(b, &c)
	return c, err
}

// UnaryInterceptor attaches claims to the context. A malformed header is
// rejected: it can only come from a bug or a bypass of Envoy.
func UnaryInterceptor(ctx context.Context, req any, _ *grpc.UnaryServerInfo, h grpc.UnaryHandler) (any, error) {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		if v := md.Get(Header); len(v) > 0 && v[0] != "" {
			c, err := decode(v[0])
			if err != nil {
				return nil, status.Error(codes.Unauthenticated, "malformed identity header")
			}
			ctx = WithClaims(ctx, c)
		}
	}
	return h(ctx, req)
}
