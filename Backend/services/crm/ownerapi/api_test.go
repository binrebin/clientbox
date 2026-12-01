package ownerapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/voicecrm/voicecrm/libs/go/dbtest"
	"github.com/voicecrm/voicecrm/services/crm/internal/pii"
	"github.com/voicecrm/voicecrm/services/crm/internal/store"
	"github.com/voicecrm/voicecrm/services/crm/migrations"
)

const (
	vendorA = "aaaaaaaa-0000-0000-0000-000000000001"
	vendorB = "bbbbbbbb-0000-0000-0000-000000000002"
)

type env struct {
	server           *Server
	now              time.Time
	passwordA        string
	passwordB        string
	numberA, numberB string
}

func setup(t *testing.T) *env {
	d, ctx := dbtest.New(t, "crm", "crm_app", migrations.Files), context.Background()
	box, err := pii.New(bytes.Repeat([]byte("p"), 32))
	if err != nil {
		t.Fatal(err)
	}
	st := store.New(d.App, box)
	e := &env{now: time.Now()}
	e.server = &Server{Store: st, Now: func() time.Time { return e.now }}
	for vendor, out := range map[string]struct {
		user     string
		password *string
		number   *string
	}{vendorA: {"asha", &e.passwordA, &e.numberA}, vendorB: {"bala", &e.passwordB, &e.numberB}} {
		if err := st.CreateVendor(ctx, vendor, "Shop of "+out.user, "en"); err != nil {
			t.Fatal(err)
		}
		branch, err := st.CreateBranch(ctx, vendor, "Main", "", "")
		if err != nil {
			t.Fatal(err)
		}
		_, number, err := st.CreateTicket(ctx, store.NewTicket{
			VendorID: vendor, BranchID: branch, CallID: "c", Kind: "complaint", Product: "mixer",
			Issue: "this is Suresh, it broke", CallerHash: "h", CallerNumber: "+919876543210",
		})
		if err != nil {
			t.Fatal(err)
		}
		*out.number = number
		if *out.password, err = st.SetOwnerPassword(ctx, vendor, out.user); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func (e *env) do(method, path, token, body string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	e.server.Handler().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func (e *env) signIn(t *testing.T, user, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]string{"username": user, "password": password})
	code, reply := e.do("POST", "/v1/owner/login", "", string(body))
	var out struct{ Token string }
	if err := json.Unmarshal([]byte(reply), &out); err != nil || code != 200 || len(out.Token) < 40 {
		t.Fatal(code, reply)
	}
	return out.Token
}

func TestNothingIsReadableWithoutASession(t *testing.T) {
	e := setup(t)
	for _, c := range [][3]string{
		{"GET", "/v1/owner/me", ""}, {"GET", "/v1/owner/tickets", ""}, {"POST", "/v1/owner/logout", ""},
		{"POST", "/v1/owner/tickets/" + e.numberA + "/status", `{"status":"closed"}`},
	} {
		for _, token := range []string{"", "made-up-token"} {
			if code, body := e.do(c[0], c[1], token, c[2]); code != http.StatusUnauthorized {
				t.Errorf("%s %s: %d %s", c[0], c[1], code, body)
			}
		}
	}
}

func TestWrongSignInsLookTheSame(t *testing.T) {
	e := setup(t)
	var replies []string
	for _, body := range []string{
		`{"username":"asha","password":"wrong"}`, `{"username":"nobody","password":"wrong"}`,
		`{"username":"asha","password":""}`, `{"username":"asha","password":"` + e.passwordB + `"}`,
	} {
		code, reply := e.do("POST", "/v1/owner/login", "", body)
		if code != 401 {
			t.Fatal(code, reply)
		}
		replies = append(replies, reply)
	}
	if replies[0] != replies[1] {
		t.Fatalf("the reply reveals whether a username exists: %v", replies)
	}
}

func TestAnOwnerSeesOnlyTheirShopAndNoCallerDetails(t *testing.T) {
	e := setup(t)
	token := e.signIn(t, "ASHA ", e.passwordA)
	_, me := e.do("GET", "/v1/owner/me", token, "")
	_, tickets := e.do("GET", "/v1/owner/tickets", token, "")
	if !strings.Contains(me, "Shop of asha") || strings.Contains(me, "bala") || !strings.Contains(tickets, e.numberA) {
		t.Fatal(me, tickets)
	}
	for _, secret := range []string{"Suresh", "98765", "it broke", "issue"} {
		if strings.Contains(tickets, secret) {
			t.Errorf("ticket list holds %q: %s", secret, tickets)
		}
	}
	if code, _ := e.do("POST", "/v1/owner/tickets/"+e.numberA+"/status", token, `{"status":"closed"}`); code != 200 {
		t.Fatal(code)
	}
	// Ticket numbers are per vendor, so another shop's number finds nothing here.
	if e.numberB != e.numberA {
		if code, _ := e.do("POST", "/v1/owner/tickets/"+e.numberB+"/status", token, `{"status":"closed"}`); code != 404 {
			t.Fatal(code)
		}
	}
	other := e.signIn(t, "bala", e.passwordB)
	if _, list := e.do("GET", "/v1/owner/tickets", other, ""); !strings.Contains(list, `"status":"open"`) {
		t.Fatalf("another vendor's ticket changed: %s", list)
	}
}

func TestSessionsEnd(t *testing.T) {
	e, ctx := setup(t), context.Background()
	live := func(token string) bool { code, _ := e.do("GET", "/v1/owner/me", token, ""); return code == 200 }

	out := e.signIn(t, "asha", e.passwordA)
	if code, _ := e.do("POST", "/v1/owner/logout", out, ""); code != 200 || live(out) {
		t.Fatal("sign-out did not end the session")
	}
	old := e.signIn(t, "asha", e.passwordA)
	e.now = e.now.Add(store.SessionTTL + time.Second)
	if live(old) {
		t.Fatal("an expired session works")
	}
	if err := e.server.Store.DropExpiredSessions(ctx, e.now); err != nil {
		t.Fatal(err)
	}
	reset := e.signIn(t, "asha", e.passwordA)
	fresh, err := e.server.Store.SetOwnerPassword(ctx, vendorA, "asha")
	if err != nil || live(reset) {
		t.Fatal("a password reset must end sessions", err)
	}
	if _, _, err := e.server.Store.SignIn(ctx, "asha", e.passwordA, e.now); !errors.Is(err, store.ErrDenied) {
		t.Fatal("the old password still works", err)
	}
	removed := e.signIn(t, "asha", fresh)
	if err := e.server.Store.RemoveOwner(ctx, vendorA, "asha"); err != nil || live(removed) {
		t.Fatal("removal must end sessions", err)
	}
}

func TestUsernamesCannotBeTakenOver(t *testing.T) {
	e, ctx := setup(t), context.Background()
	if _, err := e.server.Store.SetOwnerPassword(ctx, vendorB, "asha"); !errors.Is(err, store.ErrExists) {
		t.Fatal(err)
	}
	e.signIn(t, "asha", e.passwordA)
}
