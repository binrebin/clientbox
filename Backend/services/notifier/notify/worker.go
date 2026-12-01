// Package notify decides what each shop owner is told, and when (ADR 0016):
// urgent tickets at once, other tickets at the next morning delivery time, and
// one summary of each day's feedback, only if enough different callers gave it.
// Nothing here receives a caller's name or number.
package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"
	"unicode"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

// IST is India time, which has no daylight saving.
var IST = time.FixedZone("IST", 5*3600+1800)

// Config holds the delivery rules.
type Config struct {
	DeliverAt    time.Duration // time of day, IST, for everything that is not urgent
	MinCallers   int           // a day's summary needs this many different callers
	LookbackDays int           // how many past days to summarise after downtime
	MaxAttempts  int
	Lease        time.Duration
}

// DefaultConfig returns the agreed rules.
func DefaultConfig() Config {
	return Config{DeliverAt: 8 * time.Hour, MinCallers: 3, LookbackDays: 3, MaxAttempts: 10, Lease: 2 * time.Minute}
}

// Sender delivers one item. Delivery is at least once, so a sender must treat a
// repeated item ID as the same message.
type Sender interface {
	Name() string
	Send(ctx context.Context, it Item) error
}

// LogSender is the fake: it logs that an item would be sent, never its text.
type LogSender struct{}

// Name implements Sender.
func (LogSender) Name() string { return "fake" }

// Send implements Sender.
func (LogSender) Send(_ context.Context, it Item) error {
	slog.Info("fake delivery", "item", it.ID, "key", it.DedupeKey, "urgent", it.Urgent)
	return nil
}

// Worker moves items from the CRM and reviews to the sender.
type Worker struct {
	Store   *Store
	CRM     pb.CrmServiceClient
	Reviews pb.ReviewsServiceClient
	Sender  Sender
	Config  Config
}

// NextDelivery is the first delivery time strictly after t.
func (c Config) NextDelivery(t time.Time) time.Time {
	y, m, d := t.In(IST).Date()
	at := time.Date(y, m, d, 0, 0, 0, 0, IST).Add(c.DeliverAt)
	if !at.After(t) {
		at = at.AddDate(0, 0, 1)
	}
	return at
}

const maxDigits = 4 // a longer run of digits may be a phone number

// safe returns free text for an owner, or "" if it may hold a phone number.
// Names cannot be detected.
func safe(s string) string {
	digits := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			digits++
		}
	}
	if digits > maxDigits {
		return ""
	}
	return strings.TrimRight(strings.Join(strings.Fields(s), " "), ".")
}

var kindWords = map[string]string{
	"complaint": "complaint", "service_request": "service request", "callback": "callback request", "message": "message",
}

// TicketText is what the owner hears about a new ticket. It never repeats what
// the caller said; a short issue summary can be added once a model can write one
// that is shown to leave names out.
func TicketText(a *pb.TicketAlert) string {
	parts := []string{fmt.Sprintf("New %s, ticket %s.", kindWords[a.GetKind()], a.GetNumber())}
	if product := safe(a.GetProduct()); product != "" {
		parts = append(parts, product+".")
	}
	return strings.Join(parts, " ")
}

// TakeTickets stores waiting ticket alerts, then tells the CRM to drop them. A
// failure between the two repeats harmlessly.
func (w *Worker) TakeTickets(ctx context.Context, now time.Time) error {
	res, err := w.CRM.ListTicketAlerts(ctx, &pb.ListTicketAlertsRequest{})
	if err != nil {
		return fmt.Errorf("list ticket alerts: %w", err)
	}
	var stored []uint64
	for _, a := range res.GetAlerts() {
		after := now
		if !a.GetUrgent() {
			after = w.Config.NextDelivery(time.UnixMilli(int64(a.GetCreatedAtMs())))
		}
		if err := w.Store.Add(ctx, Item{
			DedupeKey: "ticket:" + a.GetTicketId(), VendorID: a.GetVendorId(), BranchID: a.GetBranchId(),
			Kind: "ticket", Urgent: a.GetUrgent(), Body: TicketText(a), DeliverAfter: after,
		}, now); err != nil {
			return fmt.Errorf("store ticket alert: %w", err)
		}
		stored = append(stored, a.GetId())
	}
	if len(stored) == 0 {
		return nil
	}
	_, err = w.CRM.AckTicketAlerts(ctx, &pb.AckTicketAlertsRequest{Ids: stored})
	return err
}

// Summarise stores the summary of each recent day whose delivery time has come.
// Only complete days are summarised, so the timing points to no caller. A day
// with too few callers is held back: nothing is stored or sent. It is checked
// again while it is within the lookback, in case calls arrive late.
func (w *Worker) Summarise(ctx context.Context, now time.Time) error {
	dir, err := w.CRM.GetReviewDirectory(ctx, &pb.GetReviewDirectoryRequest{})
	if err != nil {
		return fmt.Errorf("read shops: %w", err)
	}
	y, m, d := now.In(IST).Date()
	today := time.Date(y, m, d, 0, 0, 0, 0, IST)
	var failures []error
	for back := w.Config.LookbackDays; back >= 1; back-- {
		day := today.AddDate(0, 0, -back)
		if now.Before(day.AddDate(0, 0, 1).Add(w.Config.DeliverAt)) {
			continue
		}
		date := day.Format(time.DateOnly)
		keys := make([]string, len(dir.GetBranches()))
		for i, b := range dir.GetBranches() {
			keys[i] = "summary:" + b.GetBranchId() + ":" + date
		}
		done, err := w.Store.Has(ctx, keys)
		if err != nil {
			return err
		}
		for i, b := range dir.GetBranches() {
			if done[keys[i]] {
				continue
			}
			digest, err := w.Reviews.GetDailyDigest(ctx, &pb.GetDailyDigestRequest{BranchId: b.GetBranchId(), Date: date})
			if err != nil {
				failures = append(failures, fmt.Errorf("summary of %s on %s: %w", b.GetBranchId(), date, err))
				continue
			}
			if int(digest.GetCallers()) < w.Config.MinCallers || digest.GetSpokenText() == "" {
				continue
			}
			if err := w.Store.Add(ctx, Item{
				DedupeKey: keys[i], VendorID: b.GetVendorId(), BranchID: b.GetBranchId(),
				Kind: "daily_summary", Body: digest.GetSpokenText(), DeliverAfter: now,
			}, now); err != nil {
				return err
			}
		}
	}
	return errors.Join(failures...)
}

// backoff doubles from one minute to at most an hour.
func backoff(attempts int) time.Duration { return min(time.Minute<<min(attempts, 6), time.Hour) }

// Deliver sends everything that is due.
func (w *Worker) Deliver(ctx context.Context, now time.Time) error {
	items, err := w.Store.Claim(ctx, now, w.Config.Lease, 100)
	if err != nil {
		return err
	}
	for _, it := range items {
		if err := w.Sender.Send(ctx, it); err != nil {
			giveUp := it.Attempts+1 >= w.Config.MaxAttempts
			slog.Warn("delivery failed", "item", it.ID, "attempt", it.Attempts+1, "gave_up", giveUp, "err", err)
			if err := w.Store.Failed(ctx, it.ID, now.Add(backoff(it.Attempts)), giveUp); err != nil {
				return err
			}
			continue
		}
		if err := w.Store.Sent(ctx, it.ID, w.Sender.Name(), now); err != nil {
			return err
		}
	}
	return nil
}
