// Command notifier tells shop owners about new tickets and each day's feedback.
// It serves health and the owner inbox (/v1/owner/inbox) over HTTP; delivery
// rules are in package notify. SERVICE_TOKEN is its token for the CRM and reviews.
//
//	notifier            run the service
//	notifier -migrate   apply the schema as the database owner, then exit
//
// DATABASE_URL, CRM_ADDR, REVIEWS_ADDR and SENDER are required. The only sender
// is "fake", which logs and delivers nothing; items it handles are marked sent
// through "fake".
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/auth"
	"github.com/voicecrm/voicecrm/libs/go/db"
	"github.com/voicecrm/voicecrm/libs/go/health"
	"github.com/voicecrm/voicecrm/services/notifier/inbox"
	"github.com/voicecrm/voicecrm/services/notifier/migrations"
	"github.com/voicecrm/voicecrm/services/notifier/notify"
)

var migrate = flag.Bool("migrate", false, "apply database migrations and exit")

func main() {
	if health.IsHealthcheck() {
		health.Main("notifier", "8086")
		return
	}
	if err := run(); err != nil {
		slog.Error("notifier", "err", err)
		os.Exit(1)
	}
}

func seconds(name string, def int) (time.Duration, error) {
	v := os.Getenv(name)
	if v == "" {
		return time.Duration(def) * time.Second, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a whole number of seconds", name)
	}
	return time.Duration(n) * time.Second, nil
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	if *migrate {
		url := os.Getenv("MIGRATE_DATABASE_URL")
		if url == "" {
			return errors.New("MIGRATE_DATABASE_URL is required")
		}
		if err := db.Migrate(ctx, url, "notify", migrations.Files); err != nil {
			return err
		}
		// Local convenience only: create the restricted login the service uses.
		if user := os.Getenv("APP_DB_USER"); user != "" {
			return db.EnsureLogin(ctx, url, user, os.Getenv("APP_DB_PASSWORD"), "notify_app")
		}
		return nil
	}
	if os.Getenv("SENDER") != "fake" {
		return errors.New("SENDER must be set; only \"fake\" exists, and it delivers nothing")
	}
	url, crmAddr, reviewsAddr := os.Getenv("DATABASE_URL"), os.Getenv("CRM_ADDR"), os.Getenv("REVIEWS_ADDR")
	if url == "" || crmAddr == "" || reviewsAddr == "" {
		return errors.New("DATABASE_URL, CRM_ADDR and REVIEWS_ADDR are required")
	}
	poll, err := seconds("NOTIFY_POLL_SECONDS", 10)
	if err != nil {
		return err
	}
	every, err := seconds("NOTIFY_SUMMARY_SECONDS", 3600)
	if err != nil {
		return err
	}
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
	dial := func(address string) (*grpc.ClientConn, error) {
		return grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()), token)
	}
	crm, err := dial(crmAddr)
	if err != nil {
		return err
	}
	defer crm.Close()
	reviews, err := dial(reviewsAddr)
	if err != nil {
		return err
	}
	defer reviews.Close()
	worker := &notify.Worker{
		Store: &notify.Store{Pool: pool}, CRM: pb.NewCrmServiceClient(crm), Reviews: pb.NewReviewsServiceClient(reviews),
		Sender: notify.LogSender{}, Config: notify.DefaultConfig(),
	}
	slog.Warn("fake sender: nothing is pushed to a shop owner; items show in the owner inbox")
	owners := &inbox.Server{Store: worker.Store, CRM: worker.CRM, Now: time.Now}

	health.MainHandler("notifier", "8086", pool.Ping, owners.Handler(), func(ctx context.Context) error {
		tick := time.NewTicker(poll)
		defer tick.Stop()
		var summarised time.Time
		for {
			select {
			case <-ctx.Done():
				return nil
			case now := <-tick.C:
				// One failing step must not stop the others: urgent items still go out.
				tctx, cancel := context.WithTimeout(ctx, time.Minute)
				if err := worker.TakeTickets(tctx, now); err != nil {
					slog.Warn("take tickets", "err", err)
				}
				if now.Sub(summarised) >= every {
					summarised = now
					if err := worker.Summarise(tctx, now); err != nil {
						slog.Warn("daily summaries", "err", err)
					}
				}
				if err := worker.Deliver(tctx, now); err != nil {
					slog.Warn("deliver", "err", err)
				}
				cancel()
			}
		}
	})
	return nil
}
