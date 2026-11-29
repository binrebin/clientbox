package numberpool_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/services/crm/internal/numberpool"
	"github.com/voicecrm/voicecrm/services/crm/migrations"
)

const (
	vendorA, branchA = "aaaaaaaa-0000-0000-0000-000000000001", "aaaaaaaa-0000-0000-0000-0000000000b1"
	vendorB, branchB = "bbbbbbbb-0000-0000-0000-000000000002", "bbbbbbbb-0000-0000-0000-0000000000b2"
	alice, bob, eve  = "hash-alice", "hash-bob", "hash-eve"
)

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(t *testing.T, numbers int) (*numberpool.Pool, context.Context) {
	t.Helper()
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	for _, q := range []string{
		"INSERT INTO crm.vendors (id, name, default_lang) VALUES ('" + vendorA + "', 'A', 'ml'), ('" + vendorB + "', 'B', 'ta')",
		"INSERT INTO crm.branches (id, vendor_id, name) VALUES ('" + branchA + "', '" + vendorA + "', 'A'), ('" + branchB + "', '" + vendorB + "', 'B')",
	} {
		if _, err := d.Owner.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	p := &numberpool.Pool{DB: d.App, Config: numberpool.DefaultConfig()}
	p.Config.ShopLimit = 1000
	var list []string
	for i := range numbers {
		list = append(list, fmt.Sprintf("+9190000%05d", i))
	}
	if err := p.AddNumbers(ctx, list); err != nil {
		t.Fatal(err)
	}
	return p, ctx
}

func reserve(t *testing.T, p *numberpool.Pool, branch, client string, at time.Time) string {
	t.Helper()
	r, err := p.Reserve(context.Background(), branch, client, at)
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	return r.Number
}

func route(t *testing.T, p *numberpool.Pool, number, caller string, at time.Time) numberpool.Route {
	t.Helper()
	r, err := p.Route(context.Background(), number, caller, at)
	if err != nil {
		t.Fatalf("route: %v", err)
	}
	return r
}

func end(t *testing.T, p *numberpool.Pool, number string, r numberpool.Route, at time.Time) {
	t.Helper()
	if err := p.End(context.Background(), number, r.CallID, at); err != nil {
		t.Fatal(err)
	}
}

func TestLinkedCallHoldsTheLineThenReleases(t *testing.T) {
	p, ctx := setup(t, 1)
	res, err := p.Reserve(ctx, branchA, "browser-1", t0)
	if err != nil || !res.DialBy.Equal(t0.Add(30*time.Second)) || !res.ExpiresAt.Equal(t0.Add(35*time.Second)) {
		t.Fatalf("reserve: %+v %v", res, err)
	}
	n := res.Number
	call := route(t, p, n, alice, t0.Add(34*time.Second)) // inside the 5-second grace
	if !call.Matched || call.BranchID != branchA || call.CallID == 0 {
		t.Fatalf("linked call: %+v", call)
	}
	// While it runs, any other call is turned away and cannot end it.
	busy := route(t, p, n, eve, t0.Add(time.Minute))
	if busy.Matched || busy.Reason != numberpool.LineBusy || busy.CallID != 0 {
		t.Fatalf("second caller: %+v", busy)
	}
	end(t, p, n, busy, t0.Add(61*time.Second))
	if again := route(t, p, n, bob, t0.Add(62*time.Second)); again.Reason != numberpool.LineBusy {
		t.Fatalf("a rejected call must not free the line: %+v", again)
	}
	if _, err := p.Reserve(ctx, branchB, "browser-2", t0.Add(90*time.Second)); !errors.Is(err, numberpool.ErrPoolFull) {
		t.Fatalf("number in a call must not be lent: %v", err)
	}
	// After the call the link is gone: even the same caller is turned away.
	end(t, p, n, call, t0.Add(3*time.Minute))
	if redial := route(t, p, n, alice, t0.Add(3*time.Minute+time.Second)); redial.Matched || redial.Reason != numberpool.NotLinked {
		t.Fatalf("redial after the call: %+v", redial)
	}
	// And the number serves the next shop at once.
	if got := reserve(t, p, branchB, "browser-2", t0.Add(4*time.Minute)); got != n {
		t.Fatalf("number not free after the call: %s", got)
	}
}

func TestLinkIsWithdrawnAt35Seconds(t *testing.T) {
	p, ctx := setup(t, 1)
	n := reserve(t, p, branchA, "browser-1", t0)
	if r := route(t, p, n, alice, t0.Add(35*time.Second)); r.Matched || r.Reason != numberpool.NotLinked {
		t.Fatalf("call at 35 s: %+v", r)
	}
	if got := reserve(t, p, branchB, "browser-2", t0.Add(35*time.Second)); got != n {
		t.Fatal("withdrawn link must free the number")
	}
	_ = ctx
}

func TestStrangersAndWithheldCallers(t *testing.T) {
	p, ctx := setup(t, 2)
	if r := route(t, p, "+919000000000", eve, t0); r.Matched || r.Reason != numberpool.NotLinked {
		t.Fatalf("free number: %+v", r)
	}
	if r := route(t, p, "+919999999999", eve, t0); r.Matched || r.Reason != numberpool.UnknownNumber {
		t.Fatalf("unknown number: %+v", r)
	}
	n := reserve(t, p, branchA, "browser-1", t0)
	if r := route(t, p, n, "", t0.Add(10*time.Second)); !r.Matched || r.BranchID != branchA {
		t.Fatalf("withheld caller can use the link: %+v", r)
	}
	var logged int
	_ = p.DB.QueryRow(ctx, "SELECT count(*) FROM telephony.unmatched_calls").Scan(&logged)
	if logged != 2 {
		t.Fatalf("rejected calls logged: %d", logged)
	}
}

func TestLeastRecentlyUsedIsLentFirst(t *testing.T) {
	p, ctx := setup(t, 3)
	a := reserve(t, p, branchA, "browser-1", t0)
	b := reserve(t, p, branchA, "browser-2", t0)
	c := reserve(t, p, branchA, "browser-3", t0)
	if _, err := p.Reserve(ctx, branchA, "browser-4", t0); !errors.Is(err, numberpool.ErrPoolFull) {
		t.Fatalf("full pool: %v", err)
	}
	// a and c lapse at 35 s; b is used and released at 10 minutes, so it is lent last.
	call := route(t, p, b, alice, t0.Add(10*time.Second))
	end(t, p, b, call, t0.Add(10*time.Minute))
	at := t0.Add(11 * time.Minute)
	got := []string{reserve(t, p, branchB, "browser-5", at), reserve(t, p, branchB, "browser-6", at), reserve(t, p, branchB, "browser-7", at)}
	if got[2] != b {
		t.Fatalf("most recently released must be lent last: %v (a=%s b=%s c=%s)", got, a, b, c)
	}
}

func TestLostEndEventFreesTheLine(t *testing.T) {
	p, ctx := setup(t, 1)
	n := reserve(t, p, branchA, "browser-1", t0)
	route(t, p, n, alice, t0.Add(5*time.Second)) // the end event never arrives
	if _, err := p.Reserve(ctx, branchB, "browser-2", t0.Add(10*time.Minute)); !errors.Is(err, numberpool.ErrPoolFull) {
		t.Fatalf("line in a call must not be lent: %v", err)
	}
	if got := reserve(t, p, branchB, "browser-2", t0.Add(31*time.Minute)); got != n {
		t.Fatal("stuck line should free after MaxCall")
	}
}

func TestLimitsAndRetiredNumbers(t *testing.T) {
	p, ctx := setup(t, 10)
	for range 5 {
		reserve(t, p, branchA, "greedy", t0)
	}
	if _, err := p.Reserve(ctx, branchA, "greedy", t0); !errors.Is(err, numberpool.ErrRateLimited) {
		t.Fatalf("browser limit: %v", err)
	}
	reserve(t, p, branchA, "greedy", t0.Add(11*time.Minute))
	p.Config.ShopLimit = 2
	for i := range 2 {
		reserve(t, p, branchB, fmt.Sprint("shop-b-", i), t0)
	}
	if _, err := p.Reserve(ctx, branchB, "shop-b-x", t0); !errors.Is(err, numberpool.ErrRateLimited) {
		t.Fatalf("shop limit: %v", err)
	}
	if _, err := p.Reserve(ctx, "cccccccc-0000-0000-0000-000000000003", "x", t0); !errors.Is(err, numberpool.ErrNoShop) {
		t.Fatalf("unknown shop: %v", err)
	}
	q, _ := setup(t, 1)
	_ = q.Retire(ctx, "+919000000000")
	if _, err := q.Reserve(ctx, branchA, "x", t0); !errors.Is(err, numberpool.ErrPoolFull) {
		t.Fatalf("retired number lent: %v", err)
	}
}

// Many taps at once: every number goes to exactly one tap, the rest are told the pool is full.
func TestConcurrentTaps(t *testing.T) {
	const numbers, taps = 20, 60
	p, ctx := setup(t, numbers)
	var mu sync.Mutex
	got, full := map[string]int{}, 0
	var wg sync.WaitGroup
	for i := range taps {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r, err := p.Reserve(ctx, []string{branchA, branchB}[i%2], fmt.Sprint("tap-", i), t0)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case errors.Is(err, numberpool.ErrPoolFull):
				full++
			case err != nil:
				t.Error(err)
			default:
				got[r.Number]++
			}
		}()
	}
	wg.Wait()
	for n, c := range got {
		if c != 1 {
			t.Fatalf("%s lent %d times", n, c)
		}
	}
	if len(got) != numbers || full != taps-numbers {
		t.Fatalf("lent %d, full %d", len(got), full)
	}
	st, _ := p.Stats(ctx, t0)
	if st.Reserved != numbers || st.Free != 0 {
		t.Fatalf("stats %+v", st)
	}
}

func TestCleanup(t *testing.T) {
	p, ctx := setup(t, 2)
	n := reserve(t, p, branchA, "browser-1", t0)
	end(t, p, n, route(t, p, n, alice, t0.Add(time.Second)), t0.Add(time.Minute))
	live := reserve(t, p, branchA, "browser-2", t0.Add(40*24*time.Hour))
	route(t, p, "+919999999999", eve, t0)
	if err := p.Cleanup(ctx, t0.Add(40*24*time.Hour), 30*24*time.Hour); err != nil {
		t.Fatal(err)
	}
	var reservations, rejected int
	_ = p.DB.QueryRow(ctx, "SELECT count(*), (SELECT count(*) FROM telephony.unmatched_calls) FROM telephony.reservations").Scan(&reservations, &rejected)
	if reservations != 1 || rejected != 0 {
		t.Fatalf("after cleanup: %d reservations, %d rejected calls", reservations, rejected)
	}
	if r := route(t, p, live, bob, t0.Add(40*24*time.Hour+time.Second)); !r.Matched {
		t.Fatal("cleanup removed a live link")
	}
}
