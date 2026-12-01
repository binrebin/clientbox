// Command reviews turns calls into per-caller votes and shop ratings. It serves
// health over HTTP and voicecrm.v1.ReviewsService over gRPC. Every gRPC call
// needs a service token (TOKEN_<CALLER>, see grpcapi.Policy); SERVICE_TOKEN is
// its own, for the CRM.
//
//	reviews            run the service
//	reviews -migrate   apply the schema as the database owner, then exit
//
// DATABASE_URL and CRM_ADDR are required. ALLOW_MEMORY_STORE=true runs without
// either, for trying the service alone: nothing is kept, any branch ID is
// accepted, and the staff and same-owner rules cannot fire.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/auth"
	"github.com/voicecrm/voicecrm/libs/go/config"
	"github.com/voicecrm/voicecrm/libs/go/db"
	"github.com/voicecrm/voicecrm/libs/go/health"
	"github.com/voicecrm/voicecrm/services/reviews/directory"
	"github.com/voicecrm/voicecrm/services/reviews/engine"
	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/grpcapi"
	"github.com/voicecrm/voicecrm/services/reviews/migrations"
	"github.com/voicecrm/voicecrm/services/reviews/store"
)

var migrate = flag.Bool("migrate", false, "apply database migrations and exit")

func main() {
	if health.IsHealthcheck() {
		health.Main("reviews", "8084")
		return
	}
	if err := run(); err != nil {
		slog.Error("reviews", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if *migrate {
		return runMigrations(ctx)
	}

	guard, err := auth.NewGuard(grpcapi.Policy(), os.Getenv)
	if err != nil {
		return fmt.Errorf("refusing to start: %w", err)
	}
	api := &grpcapi.Server{Config: engine.DefaultConfig(), Now: time.Now}
	var ready func(context.Context) error
	url, crmAddr := os.Getenv("DATABASE_URL"), os.Getenv("CRM_ADDR")
	switch {
	case url != "" && crmAddr != "":
		pool, err := pgxpool.New(ctx, url)
		if err != nil {
			return err
		}
		defer pool.Close()
		// This role must also be unable to read the CRM's tenant tables.
		if err := db.RequireRestricted(ctx, pool, "crm"); err != nil {
			return fmt.Errorf("refusing to start: %w", err)
		}
		token, err := auth.ClientToken(os.Getenv)
		if err != nil {
			return fmt.Errorf("refusing to start: %w", err)
		}
		conn, err := grpc.NewClient(crmAddr, grpc.WithTransportCredentials(insecure.NewCredentials()), token)
		if err != nil {
			return err
		}
		defer conn.Close()
		conn.Connect() // dial now, so the first request does not pay for it
		api.Store, api.Directory = &store.Postgres{Pool: pool}, directory.CRM(pb.NewCrmServiceClient(conn))
		ready = pool.Ping
	case os.Getenv("ALLOW_MEMORY_STORE") == "true":
		slog.Warn("in-memory store and empty shop directory: for local trials only")
		api.Store, api.Directory = store.NewMemory(), directory.Static(fraud.Directory{})
		api.AllowUnknownBranches = true
	default:
		return errors.New("DATABASE_URL and CRM_ADDR are required (or ALLOW_MEMORY_STORE=true)")
	}

	health.MainReady("reviews", "8084", ready, func(ctx context.Context) error {
		ln, err := net.Listen("tcp", ":"+config.String("GRPC_PORT", "9084"))
		if err != nil {
			return err
		}
		srv := grpc.NewServer(guard.ServerOptions()...)
		pb.RegisterReviewsServiceServer(srv, api)
		go func() {
			<-ctx.Done()
			srv.GracefulStop()
		}()
		return srv.Serve(ln)
	})
	return nil
}

func runMigrations(ctx context.Context) error {
	url := os.Getenv("MIGRATE_DATABASE_URL")
	if url == "" {
		return errors.New("MIGRATE_DATABASE_URL is required")
	}
	if err := db.Migrate(ctx, url, "reviews", migrations.Files); err != nil {
		return err
	}
	// Local convenience only: create the restricted login the service uses.
	if user := os.Getenv("APP_DB_USER"); user != "" {
		return db.EnsureLogin(ctx, url, user, os.Getenv("APP_DB_PASSWORD"), "reviews_app")
	}
	return nil
}
