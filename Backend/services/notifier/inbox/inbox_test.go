package inbox

import (
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/services/notifier/migrations"
	"github.com/voicecrm/voicecrm/services/notifier/notify"
)

const (
	vendorA = "aaaaaaaa-0000-0000-0000-000000000001"
	vendorB = "bbbbbbbb-0000-0000-0000-000000000002"
)

var now = time.Date(2026, 3, 10, 10, 0, 0, 0, time.UTC)

type fakeCRM struct {
	pb.CrmServiceClient
	down bool
}

func (f *fakeCRM) VerifyOwnerSession(_ context.Context, r *pb.VerifyOwnerSessionRequest, _ ...grpc.CallOption) (*pb.VerifyOwnerSessionResponse, error) {
	if f.down {
		return nil, errors.New("down")
	}
	vendor := map[string]string{"session-a": vendorA, "session-b": vendorB}[r.SessionToken]
	if vendor == "" {
		return nil, status.Error(codes.NotFound, "no")
	}
	return &pb.VerifyOwnerSessionResponse{VendorId: vendor}, nil
}

func TestInboxShowsOnlyDueItemsOfTheSignedInVendor(t *testing.T) {
	d, ctx := dbtest.New(t, "notify", "notify_app", migrations.Files), context.Background()
	store, crm := &notify.Store{Pool: d.App}, &fakeCRM{}
	s := &Server{Store: store, CRM: crm, Now: func() time.Time { return now }}
	for i, it := range []notify.Item{
		{VendorID: vendorA, Body: "due for A", DeliverAfter: now.Add(-time.Hour)},
		{VendorID: vendorA, Body: "not yet due for A", DeliverAfter: now.Add(time.Hour)},
		{VendorID: vendorB, Body: "due for B", DeliverAfter: now.Add(-time.Hour)},
	} {
		it.DedupeKey, it.BranchID, it.Kind = fmt.Sprint("k", i), vendorA, "ticket"
		if err := store.Add(ctx, it, now); err != nil {
			t.Fatal(err)
		}
	}
	do := func(method, path, token string) (int, string) {
		r := httptest.NewRequest(method, path, strings.NewReader("{}"))
		r.Header.Set("Content-Type", "application/json")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		w := httptest.NewRecorder()
		s.Handler().ServeHTTP(w, r)
		return w.Code, w.Body.String()
	}
	for _, token := range []string{"", "made-up"} {
		if code, body := do("GET", "/v1/owner/inbox", token); code != 401 || strings.Contains(body, "due") {
			t.Fatal(code, body)
		}
	}
	code, body := do("GET", "/v1/owner/inbox", "session-a")
	if code != 200 || !strings.Contains(body, "due for A") || strings.Contains(body, "not yet") || strings.Contains(body, "for B") {
		t.Fatal(code, body)
	}
	// A failed delivery moves the retry time, not when the owner can read it.
	claimed, err := store.Claim(ctx, now, time.Minute, 10)
	if err != nil || len(claimed) == 0 {
		t.Fatal(err)
	}
	for _, c := range claimed {
		if err := store.Failed(ctx, c.ID, now.Add(time.Hour), false); err != nil {
			t.Fatal(err)
		}
	}
	if _, body := do("GET", "/v1/owner/inbox", "session-a"); !strings.Contains(body, "due for A") {
		t.Fatal(body)
	}
	items, err := store.Inbox(ctx, vendorA, now, 10)
	if err != nil || len(items) != 1 {
		t.Fatal(items, err)
	}
	path := fmt.Sprintf("/v1/owner/inbox/%d/heard", items[0].ID)
	if code, _ := do("POST", path, "session-b"); code != 404 {
		t.Fatalf("another vendor marked it: %d", code)
	}
	if _, body := do("GET", "/v1/owner/inbox", "session-a"); !strings.Contains(body, `"heard":false`) {
		t.Fatal(body)
	}
	for range 2 {
		if code, body := do("POST", path, "session-a"); code != 200 {
			t.Fatal(code, body)
		}
	}
	if _, body := do("GET", "/v1/owner/inbox", "session-a"); !strings.Contains(body, `"heard":true`) {
		t.Fatal(body)
	}
	crm.down = true
	if code, body := do("GET", "/v1/owner/inbox", "session-a"); code != 503 || strings.Contains(body, "due") {
		t.Fatalf("must fail closed: %d %s", code, body)
	}
}
