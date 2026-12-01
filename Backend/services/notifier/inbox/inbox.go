// Package inbox is the owner's list of items under /v1/owner/inbox. Every
// request carries an owner session, and the CRM says whose it is: the vendor is
// never taken from the request.
package inbox

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/notifier/notify"
)

const (
	pageSize   = 50
	rpcTimeout = 5 * time.Second
)

// Server serves the inbox.
type Server struct {
	Store *notify.Store
	CRM   pb.CrmServiceClient
	Now   func() time.Time
}

type item struct {
	ID       int64  `json:"id"`
	BranchID string `json:"branchId"`
	Kind     string `json:"kind"`
	Urgent   bool   `json:"urgent"`
	Body     string `json:"body"`
	At       string `json:"at"`
	Heard    bool   `json:"heard"`
}

// Handler routes the inbox.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/owner/inbox", s.signedIn(s.list))
	mux.HandleFunc("POST /v1/owner/inbox/{id}/heard", s.signedIn(s.heard))
	return mux
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func unavailable(w http.ResponseWriter, err error) {
	slog.Error("inbox", "err", err)
	reply(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable, retry later"})
}

func (s *Server) signedIn(next func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || token == "" {
			reply(w, http.StatusUnauthorized, map[string]string{"error": "sign-in required"})
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), rpcTimeout)
		defer cancel()
		res, err := s.CRM.VerifyOwnerSession(ctx, &pb.VerifyOwnerSessionRequest{SessionToken: token})
		switch {
		case status.Code(err) == codes.NotFound:
			reply(w, http.StatusUnauthorized, map[string]string{"error": "sign-in required"})
		case err != nil:
			unavailable(w, err) // never assume a session is good
		case res.GetVendorId() == "":
			reply(w, http.StatusUnauthorized, map[string]string{"error": "sign-in required"})
		default:
			next(w, r, res.GetVendorId())
		}
	}
}

func (s *Server) list(w http.ResponseWriter, r *http.Request, vendor string) {
	found, err := s.Store.Inbox(r.Context(), vendor, s.Now(), pageSize)
	if err != nil {
		unavailable(w, err)
		return
	}
	out := make([]item, len(found))
	for i, e := range found {
		out[i] = item{
			ID: e.ID, BranchID: e.BranchID, Kind: e.Kind, Urgent: e.Urgent, Body: e.Body,
			At: e.VisibleAt.UTC().Format(time.RFC3339), Heard: e.Heard,
		}
	}
	reply(w, http.StatusOK, map[string]any{"items": out})
}

func (s *Server) heard(w http.ResponseWriter, r *http.Request, vendor string) {
	// A cross-site HTML form cannot send this type.
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		reply(w, http.StatusUnsupportedMediaType, map[string]string{"error": "send application/json"})
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		reply(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	found, err := s.Store.MarkHeard(r.Context(), vendor, id, s.Now())
	switch {
	case err != nil:
		unavailable(w, err)
	case !found:
		reply(w, http.StatusNotFound, map[string]string{"error": "not found"})
	default:
		reply(w, http.StatusOK, map[string]bool{"ok": true})
	}
}
