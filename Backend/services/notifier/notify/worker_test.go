package notify

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/services/notifier/migrations"
)

const (
	vendor = "aaaaaaaa-0000-0000-0000-000000000001"
	branch = "bbbbbbbb-0000-0000-0000-000000000002"
)

// 10:00 IST on 10 March.
var now = time.Date(2026, 3, 10, 10, 0, 0, 0, IST)

type fakeCRM struct {
	pb.CrmServiceClient
	alerts []*pb.TicketAlert
	ackErr error
}

func (f *fakeCRM) ListTicketAlerts(context.Context, *pb.ListTicketAlertsRequest, ...grpc.CallOption) (*pb.ListTicketAlertsResponse, error) {
	return &pb.ListTicketAlertsResponse{Alerts: f.alerts}, nil
}

func (f *fakeCRM) AckTicketAlerts(_ context.Context, r *pb.AckTicketAlertsRequest, _ ...grpc.CallOption) (*pb.AckTicketAlertsResponse, error) {
	if f.ackErr == nil {
		f.alerts = slices.DeleteFunc(f.alerts, func(a *pb.TicketAlert) bool { return slices.Contains(r.Ids, a.Id) })
	}
	return &pb.AckTicketAlertsResponse{}, f.ackErr
}

func (f *fakeCRM) GetReviewDirectory(context.Context, *pb.GetReviewDirectoryRequest, ...grpc.CallOption) (*pb.GetReviewDirectoryResponse, error) {
	return &pb.GetReviewDirectoryResponse{Branches: []*pb.BranchDirectory{{BranchId: branch, VendorId: vendor}}}, nil
}

type fakeReviews struct {
	pb.ReviewsServiceClient
	callers map[string]uint32 // date -> callers
	asked   []string
}

func (f *fakeReviews) GetDailyDigest(_ context.Context, r *pb.GetDailyDigestRequest, _ ...grpc.CallOption) (*pb.GetDailyDigestResponse, error) {
	f.asked = append(f.asked, r.Date)
	n := f.callers[r.Date]
	return &pb.GetDailyDigestResponse{Calls: n, Callers: n, SpokenText: "summary of " + r.Date}, nil
}

type recorder struct {
	sent []Item
	err  error
}

func (r *recorder) Name() string { return "test" }
func (r *recorder) Send(_ context.Context, it Item) error {
	if r.err != nil {
		return r.err
	}
	r.sent = append(r.sent, it)
	return nil
}

func (r *recorder) bodies() string {
	var out []string
	for _, it := range r.sent {
		out = append(out, it.Body)
	}
	return strings.Join(out, " | ")
}

func setup(t *testing.T) (*Worker, *fakeCRM, *fakeReviews, *recorder) {
	d := dbtest.New(t, "notify", "notify_app", migrations.Files)
	crm, reviews, sender := &fakeCRM{}, &fakeReviews{callers: map[string]uint32{}}, &recorder{}
	return &Worker{Store: &Store{Pool: d.App}, CRM: crm, Reviews: reviews, Sender: sender, Config: DefaultConfig()}, crm, reviews, sender
}

func alert(id uint64, number string, urgent bool, at time.Time) *pb.TicketAlert {
	return &pb.TicketAlert{
		Id: id, TicketId: "t" + number, VendorId: vendor, BranchId: branch, Number: number,
		Kind: "complaint", Product: "Mixer", Urgent: urgent, CreatedAtMs: uint64(at.UnixMilli()),
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestUrgentTicketsGoNowAndOthersNextMorning(t *testing.T) {
	w, crm, _, sender := setup(t)
	ctx := context.Background()
	crm.alerts = []*pb.TicketAlert{alert(1, "1111", false, now), alert(2, "2222", true, now)}
	must(t, w.TakeTickets(ctx, now))
	must(t, w.Deliver(ctx, now))
	if got := sender.bodies(); got != "New complaint, ticket 2222. Mixer." {
		t.Fatalf("now: %q", got)
	}
	morning := time.Date(2026, 3, 11, 8, 0, 0, 0, IST)
	must(t, w.Deliver(ctx, morning.Add(-time.Second)))
	if len(sender.sent) != 1 {
		t.Fatal("sent before the delivery time")
	}
	must(t, w.Deliver(ctx, morning))
	must(t, w.Deliver(ctx, morning.Add(time.Hour)))
	if len(sender.sent) != 2 {
		t.Fatalf("each item once: %q", sender.bodies())
	}
}

func TestUrgentItemsAreSentFirst(t *testing.T) {
	w, crm, _, sender := setup(t)
	ctx := context.Background()
	crm.alerts = []*pb.TicketAlert{alert(1, "1111", false, now), alert(2, "2222", true, now)}
	must(t, w.TakeTickets(ctx, now))
	must(t, w.Deliver(ctx, now.AddDate(0, 0, 2)))
	if len(sender.sent) != 2 || !sender.sent[0].Urgent {
		t.Fatalf("got %q", sender.bodies())
	}
}

// A lost acknowledgement means the CRM offers the alert again.
func TestARepeatedAlertIsSentOnce(t *testing.T) {
	w, crm, _, sender := setup(t)
	ctx := context.Background()
	crm.alerts, crm.ackErr = []*pb.TicketAlert{alert(1, "1111", true, now)}, errors.New("lost")
	if w.TakeTickets(ctx, now) == nil {
		t.Fatal("expected the ack error")
	}
	must(t, w.Deliver(ctx, now))
	crm.ackErr = nil
	must(t, w.TakeTickets(ctx, now))
	must(t, w.Deliver(ctx, now.Add(time.Hour)))
	if len(sender.sent) != 1 || len(crm.alerts) != 0 {
		t.Fatal(sender.bodies(), crm.alerts)
	}
}

func TestSummariesCoverCompleteDaysWithEnoughCallers(t *testing.T) {
	w, _, reviews, sender := setup(t)
	ctx := context.Background()
	reviews.callers = map[string]uint32{"2026-03-07": 2, "2026-03-08": 3, "2026-03-09": 9, "2026-03-10": 9}
	early := time.Date(2026, 3, 10, 7, 59, 0, 0, IST) // before yesterday's delivery time
	must(t, w.Summarise(ctx, early))
	must(t, w.Deliver(ctx, early))
	if got := sender.bodies(); got != "summary of 2026-03-08" {
		t.Fatalf("early: %q", got)
	}
	for range 2 {
		must(t, w.Summarise(ctx, now))
		must(t, w.Deliver(ctx, now))
	}
	if got := sender.bodies(); got != "summary of 2026-03-08 | summary of 2026-03-09" {
		t.Fatalf("held back, today or repeated: %q", got)
	}
	if slices.Contains(reviews.asked, "2026-03-10") {
		t.Fatal("today is not complete")
	}
}

func TestFailedDeliveryRetriesWithBackoffThenGivesUp(t *testing.T) {
	w, crm, _, sender := setup(t)
	ctx := context.Background()
	w.Config.MaxAttempts = 3
	crm.alerts, sender.err = []*pb.TicketAlert{alert(1, "1111", true, now)}, errors.New("provider down")
	must(t, w.TakeTickets(ctx, now))
	at := now
	must(t, w.Deliver(ctx, at))
	if got, err := w.Store.Claim(ctx, at.Add(30*time.Second), time.Minute, 10); err != nil || len(got) != 0 {
		t.Fatal("retried too soon", got, err)
	}
	for range 2 {
		at = at.Add(time.Hour)
		must(t, w.Deliver(ctx, at))
	}
	sender.err = nil
	must(t, w.Deliver(ctx, at.Add(24*time.Hour)))
	if len(sender.sent) != 0 {
		t.Fatal("a failed item must stay failed")
	}
}

func TestClaimedItemsReturnIfTheWorkerDies(t *testing.T) {
	w, crm, _, _ := setup(t)
	ctx := context.Background()
	crm.alerts = []*pb.TicketAlert{alert(1, "1111", true, now)}
	must(t, w.TakeTickets(ctx, now))
	for _, c := range []struct {
		after time.Duration
		want  int
	}{{0, 1}, {time.Minute, 0}, {3 * time.Minute, 1}} {
		got, err := w.Store.Claim(ctx, now.Add(c.after), 2*time.Minute, 10)
		if err != nil || len(got) != c.want {
			t.Fatal(c.after, got, err)
		}
	}
}

func TestTicketTextDropsLikelyPhoneNumbers(t *testing.T) {
	a := alert(1, "4071", true, now)
	a.Product = "call me on ९८७६५ ४३२१०"
	if got := TicketText(a); got != "New complaint, ticket 4071." {
		t.Fatalf("%q", got)
	}
}
