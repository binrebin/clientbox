// Package auth authenticates service-to-service gRPC calls. Each calling
// service has its own bearer token, and a server lists the methods each caller
// may use. Everything else is refused, including methods added later.
//
// Tokens travel in clear text: gRPC must stay on a private network (Compose
// network, or the Helm chart's NetworkPolicy). TLS between services is not built.
package auth

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"slices"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// MinTokenLength is the shortest token accepted.
const MinTokenLength = 32

// Policy lists, for each caller, the full method names it may call, such as
// "/voicecrm.v1.CrmService/CreateTicket".
type Policy map[string][]string

// Env names the variable that holds a caller's token, such as TOKEN_ADMIN.
func Env(caller string) string {
	return "TOKEN_" + strings.ToUpper(strings.ReplaceAll(caller, "-", "_"))
}

type credential struct {
	caller string
	hash   [sha256.Size]byte
}

// Guard checks callers against a policy.
type Guard struct {
	credentials []credential
	policy      Policy
}

// NewGuard reads one token per caller in policy. It fails unless every token is
// present, long enough and different, so a service never starts half open.
func NewGuard(policy Policy, getenv func(string) string) (*Guard, error) {
	g := &Guard{policy: policy}
	seen := map[[sha256.Size]byte]string{}
	callers := make([]string, 0, len(policy))
	for caller := range policy {
		callers = append(callers, caller)
	}
	slices.Sort(callers)
	for _, caller := range callers {
		token := getenv(Env(caller))
		if len(token) < MinTokenLength {
			return nil, fmt.Errorf("auth: %s must be set to at least %d characters", Env(caller), MinTokenLength)
		}
		hash := sha256.Sum256([]byte(token))
		if other, ok := seen[hash]; ok {
			return nil, fmt.Errorf("auth: %s and %s must differ", Env(other), Env(caller))
		}
		seen[hash] = caller
		g.credentials = append(g.credentials, credential{caller, hash})
	}
	return g, nil
}

// Check returns Unauthenticated for a missing or unknown token and
// PermissionDenied for a known caller using a method it was not given.
func (g *Guard) Check(ctx context.Context, method string) error {
	md, _ := metadata.FromIncomingContext(ctx)
	values := md.Get("authorization")
	if len(values) != 1 {
		return status.Error(codes.Unauthenticated, "a service token is required")
	}
	token, ok := strings.CutPrefix(values[0], "Bearer ")
	if !ok {
		return status.Error(codes.Unauthenticated, "a service token is required")
	}
	hash := sha256.Sum256([]byte(token))
	caller := ""
	for _, c := range g.credentials { // compare all, so timing names no caller
		if subtle.ConstantTimeCompare(hash[:], c.hash[:]) == 1 {
			caller = c.caller
		}
	}
	if caller == "" {
		return status.Error(codes.Unauthenticated, "unknown service token")
	}
	if !slices.Contains(g.policy[caller], method) {
		return status.Errorf(codes.PermissionDenied, "%s may not call %s", caller, method)
	}
	return nil
}

// ServerOptions installs the guard on every unary and streaming call.
func (g *Guard) ServerOptions() []grpc.ServerOption {
	return []grpc.ServerOption{
		grpc.ChainUnaryInterceptor(func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
			if err := g.Check(ctx, info.FullMethod); err != nil {
				return nil, err
			}
			return next(ctx, req)
		}),
		grpc.ChainStreamInterceptor(func(srv any, stream grpc.ServerStream, info *grpc.StreamServerInfo, next grpc.StreamHandler) error {
			if err := g.Check(stream.Context(), info.FullMethod); err != nil {
				return err
			}
			return next(srv, stream)
		}),
	}
}

type bearer string

func (b bearer) GetRequestMetadata(context.Context, ...string) (map[string]string, error) {
	return map[string]string{"authorization": "Bearer " + string(b)}, nil
}

func (bearer) RequireTransportSecurity() bool { return false } // see the package comment

// WithToken sends token with every call on a connection.
func WithToken(token string) grpc.DialOption { return grpc.WithPerRPCCredentials(bearer(token)) }

// ClientToken reads the calling service's own token from SERVICE_TOKEN.
func ClientToken(getenv func(string) string) (grpc.DialOption, error) {
	token := getenv("SERVICE_TOKEN")
	if len(token) < MinTokenLength {
		return nil, fmt.Errorf("auth: SERVICE_TOKEN must be set to at least %d characters", MinTokenLength)
	}
	return WithToken(token), nil
}
