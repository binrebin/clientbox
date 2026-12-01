package health

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandler(t *testing.T) {
	cases := []struct {
		name, path string
		ready      func(context.Context) error
		want       int
	}{
		{"healthz", "/healthz", nil, http.StatusOK},
		{"readyz default", "/readyz", nil, http.StatusOK},
		{"readyz failing", "/readyz", func(context.Context) error { return errors.New("db down") }, http.StatusServiceUnavailable},
		{"healthz ignores readiness", "/healthz", func(context.Context) error { return errors.New("db down") }, http.StatusOK},
		{"unknown", "/nope", nil, http.StatusNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			Handler("svc", c.ready).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, c.path, nil))
			if rec.Code != c.want {
				t.Fatalf("got %d want %d", rec.Code, c.want)
			}
		})
	}
}

func TestServeProbeAndShutdown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- Serve(ctx, ln, Handler("svc", nil)) }()
	if err := Probe("http://" + ln.Addr().String() + "/healthz"); err != nil {
		t.Fatalf("probe: %v", err)
	}
	if err := Probe("http://" + ln.Addr().String() + "/nope"); err == nil {
		t.Fatal("probe of unknown path should fail")
	}
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("shutdown: %v", err)
	}
}

func TestCheckSelfFailsWhenADependencyIsDown(t *testing.T) {
	var down error
	srv := httptest.NewServer(Handler("svc", func(context.Context) error { return down }))
	defer srv.Close()
	if err := CheckSelf(srv.URL); err != nil {
		t.Fatalf("ready service: %v", err)
	}
	down = errors.New("db down")
	if err := CheckSelf(srv.URL); err == nil {
		t.Fatal("a service with its database down must fail the check")
	}
}

func TestRunAllStopsEveryWorkerWhenOneFails(t *testing.T) {
	boom := errors.New("boom")
	err := RunAll(context.Background(),
		func(context.Context) error { return boom },
		func(ctx context.Context) error { <-ctx.Done(); return nil },
	)
	if !errors.Is(err, boom) {
		t.Fatalf("got %v", err)
	}
}
