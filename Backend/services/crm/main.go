// Command crm owns vendors, branches, tickets and FAQs. It serves health over
// HTTP, the owner API under /v1/owner/ and, over gRPC, CrmService,
// CrmAdminService and CallRoutingService. Every gRPC call needs a service token
// (TOKEN_<CALLER>, see grpcapi.Policy).
//
//	crm            run the service as the restricted database user
//	crm -migrate   apply the schema as the database owner, then exit
package main

import (
	"context"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"

	"github.com/voicecrm/voicecrm/libs/go/auth"
	"github.com/voicecrm/voicecrm/libs/go/config"
	"github.com/voicecrm/voicecrm/libs/go/db"
	"github.com/voicecrm/voicecrm/libs/go/health"
	"github.com/voicecrm/voicecrm/services/crm/grpcapi"
	"github.com/voicecrm/voicecrm/services/crm/internal/numberpool"
	"github.com/voicecrm/voicecrm/services/crm/internal/pii"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
	"github.com/voicecrm/voicecrm/services/crm/migrations"
	"github.com/voicecrm/voicecrm/services/crm/ownerapi"
)

var migrate = flag.Bool("migrate", false, "apply database migrations and exit")

func main() {
	if health.IsHealthcheck() {
		health.Main("crm", "8083")
		return
	}
	if err := run(); err != nil {
		slog.Error("crm", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if *migrate {
		return runMigrations(ctx)
	}

	hashKey, err := key("CALLER_HASH_KEY")
	if err != nil {
		return err
	}
	phoneKey, err := key("PHONE_ENC_KEY")
	if err != nil {
		return err
	}
	box, err := pii.New(phoneKey)
	if err != nil {
		return err
	}
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		return errors.New("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.RequireRestricted(ctx, pool, "crm"); err != nil {
		return fmt.Errorf("refusing to start: %w", err)
	}

	api := &grpcapi.Server{Store: store.New(pool, box), HashKey: hashKey}
	guard, err := auth.NewGuard(grpcapi.Policy(), os.Getenv)
	if err != nil {
		return fmt.Errorf("refusing to start: %w", err)
	}
	owners := &ownerapi.Server{Store: api.Store, Now: time.Now}
	numbers := &numberpool.Pool{DB: pool, Config: numberpool.DefaultConfig()}
	routing := &grpcapi.Routing{Pool: numbers, HashKey: hashKey, Now: time.Now}
	health.MainHandler("crm", "8083", pool.Ping, owners.Handler(), func(ctx context.Context) error {
		ln, err := net.Listen("tcp", ":"+config.String("GRPC_PORT", "9083"))
		if err != nil {
			return err
		}
		srv := grpc.NewServer(guard.ServerOptions()...)
		api.Register(srv)
		routing.Register(srv)
		go func() {
			<-ctx.Done()
			srv.GracefulStop()
		}()
		return srv.Serve(ln)
	}, func(ctx context.Context) error {
		// Hourly: drop expired caller links and pool history older than 30 days.
		t := time.NewTicker(time.Hour)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-t.C:
				if err := numbers.Cleanup(ctx, time.Now(), 30*24*time.Hour); err != nil {
					slog.Warn("number pool cleanup", "err", err)
				}
				if err := api.Store.DropExpiredSessions(ctx, time.Now()); err != nil {
					slog.Warn("session cleanup", "err", err)
				}
			}
		}
	})
	return nil
}

func runMigrations(ctx context.Context) error {
	url := os.Getenv("MIGRATE_DATABASE_URL")
	if url == "" {
		return errors.New("MIGRATE_DATABASE_URL is required")
	}
	if err := db.Migrate(ctx, url, "crm", migrations.Files); err != nil {
		return err
	}
	// Local convenience only: create the restricted login the service uses.
	if user := os.Getenv("APP_DB_USER"); user != "" {
		return db.EnsureLogin(ctx, url, user, os.Getenv("APP_DB_PASSWORD"), "crm_app")
	}
	return nil
}

// key reads a base64 key of 32 bytes. There is no default, on purpose.
func key(name string) ([]byte, error) {
	b, err := base64.StdEncoding.DecodeString(os.Getenv(name))
	if err != nil || len(b) != 32 {
		return nil, fmt.Errorf("%s must be 32 bytes, base64 encoded", name)
	}
	return b, nil
}
