package grpcapi

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/libs/go/phone"
	"github.com/voicecrm/voicecrm/services/crm/internal/pii"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
	"github.com/voicecrm/voicecrm/services/crm/migrations"
)

var hashKey = bytes.Repeat([]byte("h"), 32)

type env struct {
	crm            pb.CrmServiceClient
	admin          pb.CrmAdminServiceClient
	db             dbtest.DB
	store          *store.Store
	box            *pii.Box
	vendor, branch string
}

func setup(t *testing.T) *env {
	d := dbtest.New(t, "crm", "crm_app", migrations.Files)
	box, err := pii.New(bytes.Repeat([]byte("p"), 32))
	if err != nil {
		t.Fatal(err)
	}
	e := &env{db: d, box: box, store: store.New(d.App, box)}
	ln := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	(&Server{Store: e.store, HashKey: hashKey}).Register(srv)
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return ln.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	e.crm, e.admin = pb.NewCrmServiceClient(conn), pb.NewCrmAdminServiceClient(conn)
	e.vendor, e.branch = e.shop(t, "Sample Stores")
	return e
}

func (e *env) shop(t *testing.T, name string) (vendor, branch string) {
	t.Helper()
	ctx := context.Background()
	v, err := e.admin.CreateVendor(ctx, &pb.CreateVendorRequest{Name: name, DefaultLang: "ml"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := e.admin.CreateBranch(ctx, &pb.CreateBranchRequest{VendorId: v.VendorId, Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return v.VendorId, b.BranchId
}

func (e *env) ticket(call string) *pb.CreateTicketRequest {
	return &pb.CreateTicketRequest{
		VendorId: e.vendor, BranchId: e.branch, CallId: call, Kind: "complaint",
		Product: "mixer", Issue: "not working", CallerNumber: "98765 43210",
	}
}

func code(err error) codes.Code { return status.Code(err) }

func TestResolveNumber(t *testing.T) {
	e, ctx := setup(t), context.Background()
	assign := &pb.AssignNumberRequest{VendorId: e.vendor, BranchId: e.branch, Did: "080 4000 1234"}
	if _, err := e.admin.AssignNumber(ctx, assign); err != nil {
		t.Fatal(err)
	}
	got, err := e.crm.ResolveNumber(ctx, &pb.ResolveNumberRequest{DialedNumber: "+918040001234"})
	if err != nil || got.VendorId != e.vendor || got.BranchId != e.branch || got.DefaultLang != "ml" {
		t.Fatal(got, err)
	}
	if _, err := e.crm.ResolveNumber(ctx, &pb.ResolveNumberRequest{DialedNumber: "+918040009999"}); code(err) != codes.NotFound {
		t.Fatal(err)
	}
	// One number cannot be claimed by a second shop.
	other, otherBranch := e.shop(t, "Other")
	_, err = e.admin.AssignNumber(ctx, &pb.AssignNumberRequest{VendorId: other, BranchId: otherBranch, Did: "+918040001234"})
	if code(err) != codes.AlreadyExists {
		t.Fatal(err)
	}
}

func TestKnowledgeBase(t *testing.T) {
	e, ctx := setup(t), context.Background()
	for lang, f := range map[string][2]string{
		"en": {"What is the price of a mixer?", "The mixer is 2500 rupees."},
		"hi": {"दुकान कब खुलती है?", "सुबह 9 बजे।"},
		"ta": {"கடை எப்போது திறக்கும்?", "காலை 9 மணிக்கு."},
		"ml": {"കട എപ്പോൾ തുറക്കും?", "രാവിലെ 9 മണിക്ക്."},
	} {
		if _, err := e.admin.CreateFaq(ctx, &pb.CreateFaqRequest{VendorId: e.vendor, Lang: lang, Questions: []string{f[0]}, Answer: f[1]}); err != nil {
			t.Fatal(err)
		}
		got, err := e.crm.AnswerFromKnowledgeBase(ctx, &pb.AnswerFromKnowledgeBaseRequest{VendorId: e.vendor, Lang: lang, Question: f[0]})
		if err != nil || !got.Found || got.Answer != f[1] || got.SourceId == "" {
			t.Fatal(lang, got, err)
		}
	}
	other, _ := e.shop(t, "Other")
	for name, q := range map[string]*pb.AnswerFromKnowledgeBaseRequest{
		"another product":   {VendorId: e.vendor, Lang: "en", Question: "What is the price of a grinder?"},
		"a longer product":  {VendorId: e.vendor, Lang: "en", Question: "What is the price of a mixer grinder?"},
		"wrong language":    {VendorId: e.vendor, Lang: "ta", Question: "What is the price of a mixer?"},
		"another vendor":    {VendorId: other, Lang: "en", Question: "What is the price of a mixer?"},
		"Hindi, other word": {VendorId: e.vendor, Lang: "hi", Question: "दुकान कब बंद होती है?"},
	} {
		got, err := e.crm.AnswerFromKnowledgeBase(ctx, q)
		if err != nil || got.Found || got.Answer != "" {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
}

func TestTicketsAreIdempotentPrivateAndEncrypted(t *testing.T) {
	e, ctx := setup(t), context.Background()
	first, err := e.crm.CreateTicket(ctx, e.ticket("call-1"))
	if err != nil || len(first.Number) != 4 {
		t.Fatal(first, err)
	}
	again, err := e.crm.CreateTicket(ctx, e.ticket("call-1"))
	if err != nil || again.TicketId != first.TicketId || again.Number != first.Number {
		t.Fatal(again, err)
	}
	changed := e.ticket("call-1")
	changed.Issue = "different"
	if _, err := e.crm.CreateTicket(ctx, changed); code(err) != codes.AlreadyExists {
		t.Fatal(err)
	}
	withheld := e.ticket("call-2")
	withheld.CallerNumber = "anonymous"
	if _, err := e.crm.CreateTicket(ctx, withheld); err != nil {
		t.Fatalf("a withheld number must not lose the complaint: %v", err)
	}

	list, err := e.admin.ListTickets(ctx, &pb.ListTicketsRequest{VendorId: e.vendor})
	if err != nil || len(list.Tickets) != 2 {
		t.Fatal(list, err)
	}
	hash, _ := phone.Hash(hashKey, "9876543210")
	if text := list.String(); strings.Contains(text, "9876543210") || strings.Contains(text, "43210") || strings.Contains(text, hash) {
		t.Fatalf("the vendor view leaks the caller: %s", text)
	}

	var sealed []byte
	var stored string
	var customers int
	if err := e.db.Owner.QueryRow(ctx, "SELECT phone_enc, caller_hash, (SELECT count(*) FROM crm.customers) FROM crm.customers").
		Scan(&sealed, &stored, &customers); err != nil {
		t.Fatal(err)
	}
	if customers != 1 || stored != hash || bytes.Contains(sealed, []byte("9876543210")) {
		t.Fatalf("customers=%d, phone stored in the clear or wrong hash", customers)
	}
	if plain, err := e.box.Open(e.vendor, sealed); err != nil || plain != "+919876543210" {
		t.Fatal(plain, err)
	}
	if _, err := e.box.Open("another-vendor", sealed); err == nil {
		t.Fatal("ciphertext opened for another vendor")
	}

	other, _ := e.shop(t, "Other")
	if got, _ := e.admin.ListTickets(ctx, &pb.ListTicketsRequest{VendorId: other}); len(got.GetTickets()) != 0 {
		t.Fatal("another vendor sees these tickets")
	}
	update := &pb.UpdateTicketStatusRequest{VendorId: other, Number: first.Number, Status: "closed"}
	if _, err := e.admin.UpdateTicketStatus(ctx, update); code(err) != codes.NotFound {
		t.Fatal(err)
	}
	update.VendorId = e.vendor
	closedAt := func() (isSet bool) {
		if err := e.db.Owner.QueryRow(ctx, "SELECT closed_at IS NOT NULL FROM crm.tickets WHERE number = $1", first.Number).Scan(&isSet); err != nil {
			t.Fatal(err)
		}
		return isSet
	}
	if _, err := e.admin.UpdateTicketStatus(ctx, update); err != nil || !closedAt() {
		t.Fatal(err)
	}
	update.Status = "open"
	if _, err := e.admin.UpdateTicketStatus(ctx, update); err != nil || closedAt() {
		t.Fatal("reopening must clear closed_at", err)
	}
	// A ticket cannot be filed against another shop's branch.
	stolen := e.ticket("call-3")
	stolen.VendorId = other
	if _, err := e.crm.CreateTicket(ctx, stolen); code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
}

// Retries of one call and many calls at once: one ticket per call, all numbers
// distinct, even when the generator keeps colliding.
func TestTicketNumbersUnderConcurrency(t *testing.T) {
	e, ctx := setup(t), context.Background()
	var mu sync.Mutex
	var n int
	// Only 20 distinct 4-digit numbers: the rest must grow to 5 digits.
	e.store.NewNumber = func(length int) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		n++
		if length == 4 {
			return fmt.Sprint(4000 + n%20), nil
		}
		return fmt.Sprint(50000 + n), nil
	}
	const calls, retries = 60, 3
	numbers := make([]string, calls*retries)
	var wg sync.WaitGroup
	for i := range numbers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := e.crm.CreateTicket(ctx, e.ticket(fmt.Sprint("call-", i%calls)))
			if err != nil {
				t.Error(err)
				return
			}
			numbers[i] = res.Number
		}()
	}
	wg.Wait()
	seen := map[string]int{}
	for i, num := range numbers {
		if other, ok := seen[num]; ok && other != i%calls {
			t.Fatalf("number %s given to calls %d and %d", num, other, i%calls)
		}
		seen[num] = i % calls
	}
	if len(seen) != calls {
		t.Fatalf("%d distinct numbers for %d calls", len(seen), calls)
	}
}

func TestReviewDirectory(t *testing.T) {
	e, ctx := setup(t), context.Background()
	for range 2 { // adding twice is harmless
		if _, err := e.admin.AddStaffNumber(ctx, &pb.AddStaffNumberRequest{VendorId: e.vendor, PhoneNumber: "9000000001"}); err != nil {
			t.Fatal(err)
		}
	}
	other, otherBranch := e.shop(t, "Other")
	got, err := e.crm.GetReviewDirectory(ctx, &pb.GetReviewDirectoryRequest{})
	if err != nil || len(got.Branches) != 2 {
		t.Fatal(got, err)
	}
	hash, _ := phone.Hash(hashKey, "+919000000001")
	for _, b := range got.Branches {
		switch b.BranchId {
		case e.branch:
			if b.VendorId != e.vendor || len(b.StaffCallerHashes) != 1 || b.StaffCallerHashes[0] != hash {
				t.Fatal(b)
			}
		case otherBranch:
			if b.VendorId != other || len(b.StaffCallerHashes) != 0 {
				t.Fatal(b)
			}
		}
	}
}

func TestValidation(t *testing.T) {
	e, ctx := setup(t), context.Background()
	bad := func(name string, err error) {
		if code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := e.admin.CreateVendor(ctx, &pb.CreateVendorRequest{Name: " ", DefaultLang: "en"})
	bad("blank name", err)
	_, err = e.admin.CreateVendor(ctx, &pb.CreateVendorRequest{Name: "x", DefaultLang: "english"})
	bad("language", err)
	_, err = e.admin.ListTickets(ctx, &pb.ListTicketsRequest{VendorId: "' OR 1=1 --"})
	bad("vendor id", err)
	_, err = e.admin.CreateFaq(ctx, &pb.CreateFaqRequest{VendorId: e.vendor, Lang: "en", Questions: []string{"the a is"}, Answer: "x"})
	bad("question of filler words", err)
	for name, edit := range map[string]func(*pb.CreateTicketRequest){
		"kind":       func(r *pb.CreateTicketRequest) { r.Kind = "other" },
		"no call id": func(r *pb.CreateTicketRequest) { r.CallId = "" },
		"long issue": func(r *pb.CreateTicketRequest) { r.Issue = strings.Repeat("x", 2001) },
		"NUL byte":   func(r *pb.CreateTicketRequest) { r.Issue = "a\x00b" },
	} {
		r := e.ticket("c")
		edit(r)
		_, err := e.crm.CreateTicket(ctx, r)
		bad(name, err)
	}
}
