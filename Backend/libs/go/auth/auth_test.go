package auth

import (
	"context"
	"net"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

var env = map[string]string{
	"TOKEN_ADMIN": strings.Repeat("a", 32), "TOKEN_CATALOG_API": strings.Repeat("c", 32),
}

func getenv(name string) string { return env[name] }

var policy = Policy{"admin": {"/grpc.health.v1.Health/Check"}, "catalog-api": {}}

func TestEveryCallNeedsAPermittedToken(t *testing.T) {
	guard, err := NewGuard(policy, getenv)
	if err != nil {
		t.Fatal(err)
	}
	ln := bufconn.Listen(1 << 16)
	srv := grpc.NewServer(guard.ServerOptions()...)
	healthpb.RegisterHealthServer(srv, health.NewServer())
	go func() { _ = srv.Serve(ln) }()
	defer srv.Stop()
	call := func(stream bool, options ...grpc.DialOption) codes.Code {
		conn, err := grpc.NewClient("passthrough:///x", append(options,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
			grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return ln.DialContext(ctx) }))...)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		client := healthpb.NewHealthClient(conn)
		if !stream {
			_, err = client.Check(ctx, &healthpb.HealthCheckRequest{})
			return status.Code(err)
		}
		watch, err := client.Watch(ctx, &healthpb.HealthCheckRequest{})
		if err == nil {
			_, err = watch.Recv()
		}
		return status.Code(err)
	}
	for name, c := range map[string]struct {
		got, want codes.Code
	}{
		"no token":                {call(false), codes.Unauthenticated},
		"wrong token":             {call(false, WithToken(strings.Repeat("z", 32))), codes.Unauthenticated},
		"permitted":               {call(false, WithToken(env["TOKEN_ADMIN"])), codes.OK},
		"known but not permitted": {call(false, WithToken(env["TOKEN_CATALOG_API"])), codes.PermissionDenied},
		"stream without token":    {call(true), codes.Unauthenticated},
		"unlisted stream method":  {call(true, WithToken(env["TOKEN_ADMIN"])), codes.PermissionDenied},
	} {
		if c.got != c.want {
			t.Errorf("%s: %v, want %v", name, c.got, c.want)
		}
	}
}

func TestAServiceNeverStartsHalfOpen(t *testing.T) {
	for name, tokens := range map[string]map[string]string{
		"missing": {"TOKEN_ADMIN": env["TOKEN_ADMIN"]},
		"short":   {"TOKEN_ADMIN": env["TOKEN_ADMIN"], "TOKEN_CATALOG_API": "short"},
		"shared":  {"TOKEN_ADMIN": env["TOKEN_ADMIN"], "TOKEN_CATALOG_API": env["TOKEN_ADMIN"]},
	} {
		if _, err := NewGuard(policy, func(k string) string { return tokens[k] }); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := ClientToken(func(string) string { return "" }); err == nil {
		t.Error("empty client token accepted")
	}
}
