package grpcapi

import (
	"context"
	"math"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc/codes"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/phone"
	"github.com/voicecrm/voicecrm/services/crm/internal/numberpool"
)

func (e *env) listing() *pb.SetBranchListingRequest {
	return &pb.SetBranchListingRequest{
		VendorId: e.vendor, BranchId: e.branch, Listed: true,
		Locality: "Kochi", Region: "Kerala", Lat: 9.93, Lng: 76.26, Languages: []string{"ml", "en"},
	}
}

func TestShopsArePublicOnlyWhileListed(t *testing.T) {
	e, ctx := setup(t), context.Background()
	public := func() []*pb.PublicShop {
		res, err := e.crm.ListPublicShops(ctx, &pb.ListPublicShopsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		return res.Shops
	}
	if got := public(); len(got) != 0 {
		t.Fatalf("a new branch must be private: %v", got)
	}
	first, err := e.admin.SetBranchListing(ctx, e.listing())
	if err != nil || !strings.HasPrefix(first.Slug, "sample-stores-kochi-") || len(first.QrCode) != 8 {
		t.Fatal(first, err)
	}
	got := public()
	if len(got) != 1 || got[0].BranchId != e.branch || got[0].QrCode != first.QrCode || got[0].Name != "Sample Stores" ||
		math.Abs(got[0].Lat-9.93) > 1e-6 || math.Abs(got[0].Lng-76.26) > 1e-6 || got[0].Phone != "" || len(got[0].Languages) != 2 {
		t.Fatalf("got %v", got)
	}
	// Changing details keeps the printed code and address.
	change := e.listing()
	change.Locality, change.Listed = "Aluva", false
	again, err := e.admin.SetBranchListing(ctx, change)
	if err != nil || again.Slug != first.Slug || again.QrCode != first.QrCode {
		t.Fatal(again, err)
	}
	if got := public(); len(got) != 0 {
		t.Fatalf("an unlisted branch is still public: %v", got)
	}
}

func TestListingIsValidatedAndTenantBound(t *testing.T) {
	e, ctx := setup(t), context.Background()
	other, _ := e.shop(t, "Other")
	stolen := e.listing()
	stolen.VendorId = other
	if _, err := e.admin.SetBranchListing(ctx, stolen); code(err) != codes.NotFound {
		t.Fatalf("another vendor's branch: %v", err)
	}
	for name, edit := range map[string]func(*pb.SetBranchListingRequest){
		"no locality":  func(r *pb.SetBranchListingRequest) { r.Locality = " " },
		"no position":  func(r *pb.SetBranchListingRequest) { r.Lat, r.Lng = 0, 0 },
		"NaN":          func(r *pb.SetBranchListingRequest) { r.Lat = math.NaN() },
		"off the map":  func(r *pb.SetBranchListingRequest) { r.Lng = 200 },
		"bad language": func(r *pb.SetBranchListingRequest) { r.Languages = []string{"<b>"} },
	} {
		r := e.listing()
		edit(r)
		if _, err := e.admin.SetBranchListing(ctx, r); code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Reviews needs the same hash the CRM uses for staff, without holding the key.
func TestRouteCallReturnsTheCallerHashOnlyForAMatchedCall(t *testing.T) {
	e, ctx := setup(t), context.Background()
	pool := &numberpool.Pool{DB: e.db.App, Config: numberpool.DefaultConfig()}
	routing := &Routing{Pool: pool, HashKey: hashKey, Now: time.Now}
	number := "+910000000001"
	if err := pool.AddNumbers(ctx, []string{number}); err != nil {
		t.Fatal(err)
	}
	call := &pb.RouteCallRequest{PoolNumber: number, CallerNumber: "98765 43210"}
	before, err := routing.RouteCall(ctx, call)
	if err != nil || before.Matched || before.CallerHash != "" {
		t.Fatal(before, err)
	}
	if _, err := routing.ReserveNumber(ctx, &pb.ReserveNumberRequest{BranchId: e.branch, ClientKey: "test-client-key-0001"}); err != nil {
		t.Fatal(err)
	}
	got, err := routing.RouteCall(ctx, call)
	want, _ := phone.Hash(hashKey, "+919876543210")
	if err != nil || !got.Matched || got.CallerHash != want {
		t.Fatal(got, err)
	}
}

func TestEachNewTicketRaisesOneAnonymousAlert(t *testing.T) {
	e, ctx := setup(t), context.Background()
	request := e.ticket("call-1")
	request.Priority = true
	for range 2 { // a retried call must not alert twice
		if _, err := e.crm.CreateTicket(ctx, request); err != nil {
			t.Fatal(err)
		}
	}
	list := func() []*pb.TicketAlert {
		res, err := e.crm.ListTicketAlerts(ctx, &pb.ListTicketAlertsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		return res.Alerts
	}
	got := list()
	if len(got) != 1 || !got[0].Urgent || got[0].Product != "mixer" || got[0].VendorId != e.vendor {
		t.Fatalf("got %v", got)
	}
	if s := got[0].String(); strings.Contains(s, "98765") || strings.Contains(s, "not working") {
		t.Fatalf("alert holds the caller's number or words: %v", got[0])
	}
	if _, err := e.crm.AckTicketAlerts(ctx, &pb.AckTicketAlertsRequest{Ids: []uint64{got[0].Id}}); err != nil {
		t.Fatal(err)
	}
	if left := list(); len(left) != 0 {
		t.Fatalf("not removed: %v", left)
	}
}
