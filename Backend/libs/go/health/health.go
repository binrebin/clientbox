// Package health runs the HTTP health endpoints shared by all Go services.
package health

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Handler serves /healthz (process alive) and /readyz (dependencies usable).
// A nil ready func means the service is always ready.
func Handler(service string, ready func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, service, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if ready != nil {
			if err := ready(r.Context()); err != nil {
				slog.Warn("not ready", "service", service, "err", err)
				reply(w, http.StatusServiceUnavailable, service, "unavailable")
				return
			}
		}
		reply(w, http.StatusOK, service, "ok")
	})
	return mux
}

func reply(w http.ResponseWriter, code int, service, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"service": service, "status": status})
}

// WithAPI sends /v1/ to api and everything else to the health endpoints.
func WithAPI(healthz, api http.Handler) http.Handler {
	if api == nil {
		return healthz
	}
	mux := http.NewServeMux()
	mux.Handle("/v1/", api)
	mux.Handle("/", healthz)
	return mux
}

// Probe reports an error unless url answers 200. It backs the -healthcheck flag,
// because the runtime image has no shell or curl.
func Probe(url string) error {
	c := &http.Client{Timeout: 2 * time.Second}
	res, err := c.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("status %d", res.StatusCode)
	}
	return nil
}

var check = flag.Bool("healthcheck", false, "probe the local /readyz and exit")

func parseFlags() { flag.Parse() }

// IsHealthcheck parses the flags and reports whether this run is only a probe,
// so a service can skip connecting to its dependencies.
func IsHealthcheck() bool {
	if !flag.Parsed() {
		parseFlags()
	}
	return *check
}

// CheckSelf is what -healthcheck runs against the service at base. It asks
// /readyz, so a service whose dependencies are down is reported unhealthy.
func CheckSelf(base string) error { return Probe(base + "/readyz") }

// Worker is a long-running part of a service. It must return when ctx is cancelled.
type Worker func(ctx context.Context) error

// Main is the entry point of a service: serve health, and run any workers,
// until SIGINT/SIGTERM. If one part fails, the others are stopped too.
func Main(service, defaultPort string, workers ...Worker) {
	MainReady(service, defaultPort, nil, workers...)
}

// MainReady is Main for a service with dependencies: ready backs /readyz. Use
// Setup for work that must succeed before serving.
func MainReady(service, defaultPort string, ready func(context.Context) error, workers ...Worker) {
	MainHandler(service, defaultPort, ready, nil, workers...)
}

// MainHandler is MainReady for a service with an HTTP API: api serves the paths
// under /v1/ on the same port as the health endpoints.
func MainHandler(service, defaultPort string, ready func(context.Context) error, api http.Handler, workers ...Worker) {
	IsHealthcheck()

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	if *check {
		if err := CheckSelf("http://127.0.0.1:" + port); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ln, err := net.Listen("tcp", ":"+port)
	if err != nil {
		slog.Error("listen", "service", service, "err", err)
		os.Exit(1)
	}
	slog.Info("listening", "service", service, "addr", ln.Addr().String())
	all := append([]Worker{func(ctx context.Context) error {
		return Serve(ctx, ln, WithAPI(Handler(service, ready), api))
	}}, workers...)
	if err := RunAll(ctx, all...); err != nil {
		slog.Error("serve", "service", service, "err", err)
		os.Exit(1)
	}
}

// RunAll runs workers together and returns their errors once all have stopped.
// The first one to return cancels the rest.
func RunAll(ctx context.Context, workers ...Worker) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	errc := make(chan error, len(workers))
	for _, w := range workers {
		go func() {
			err := w(ctx)
			cancel()
			errc <- err
		}()
	}
	var errs []error
	for range workers {
		errs = append(errs, <-errc)
	}
	return errors.Join(errs...)
}

// Serve runs h on ln until ctx is cancelled, then shuts down gracefully.
func Serve(ctx context.Context, ln net.Listener, h http.Handler) error {
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	sctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(sctx); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
