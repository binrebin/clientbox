// Package ownerapi is the shop owner's HTTP API under /v1/owner/. The vendor is
// always taken from the session, never from the request.
//
// Ticket replies leave out the issue text: it is the caller's own words and may
// name them (ADR 0016).
package ownerapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/voicecrm/voicecrm/services/crm/internal/store"
)

const maxBody = 4 << 10

var statuses = []string{"open", "in_progress", "closed"}

// Server serves the owner API.
type Server struct {
	Store *store.Store
	Now   func() time.Time
}

type ticket struct {
	Number    string `json:"number"`
	BranchID  string `json:"branchId"`
	Kind      string `json:"kind"`
	Product   string `json:"product"`
	Urgent    bool   `json:"urgent"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
}

// Handler routes the API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/owner/login", s.login)
	mux.HandleFunc("POST /v1/owner/logout", s.signedIn(s.logout))
	mux.HandleFunc("GET /v1/owner/me", s.signedIn(s.me))
	mux.HandleFunc("GET /v1/owner/tickets", s.signedIn(s.tickets))
	mux.HandleFunc("POST /v1/owner/tickets/{number}/status", s.signedIn(s.setStatus))
	return mux
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, store.ErrDenied):
		reply(w, http.StatusUnauthorized, map[string]string{"error": "sign-in refused"})
	case errors.Is(err, store.ErrNotFound):
		reply(w, http.StatusNotFound, map[string]string{"error": "not found"})
	default:
		slog.Error("owner api", "err", err)
		reply(w, http.StatusServiceUnavailable, map[string]string{"error": "unavailable, retry later"})
	}
}

// read decodes a small JSON body. Requiring the JSON type stops cross-site forms.
func read(w http.ResponseWriter, r *http.Request, into any) bool {
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		reply(w, http.StatusUnsupportedMediaType, map[string]string{"error": "send application/json"})
		return false
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(into); err != nil {
		reply(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return false
	}
	return true
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct{ Username, Password string }
	if !read(w, r, &in) {
		return
	}
	token, expires, err := s.Store.SignIn(r.Context(), strings.ToLower(strings.TrimSpace(in.Username)),
		strings.TrimSpace(in.Password), s.Now())
	if err != nil {
		if errors.Is(err, store.ErrDenied) {
			slog.Warn("owner sign-in refused")
		}
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"token": token, "expiresInSeconds": int(expires.Sub(s.Now()).Seconds())})
}

type handler func(ctx context.Context, w http.ResponseWriter, r *http.Request, vendor, token string)

func (s *Server) signedIn(next handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		vendor, err := s.Store.Session(r.Context(), token, s.Now())
		if err != nil {
			fail(w, err)
			return
		}
		next(r.Context(), w, r, vendor, token)
	}
}

func (s *Server) logout(ctx context.Context, w http.ResponseWriter, _ *http.Request, vendor, token string) {
	if err := s.Store.SignOut(ctx, vendor, token); err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) me(ctx context.Context, w http.ResponseWriter, _ *http.Request, vendor, _ string) {
	shop, err := s.Store.Shop(ctx, vendor)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]any{"name": shop.Name, "branches": append([]store.ShopBranch{}, shop.Branches...)})
}

func (s *Server) tickets(ctx context.Context, w http.ResponseWriter, _ *http.Request, vendor, _ string) {
	found, err := s.Store.Tickets(ctx, vendor)
	if err != nil {
		fail(w, err)
		return
	}
	out := make([]ticket, len(found))
	for i, t := range found {
		out[i] = ticket{
			Number: t.Number, BranchID: t.BranchID, Kind: t.Kind, Product: t.Product, Urgent: t.Priority,
			Status: t.Status, CreatedAt: t.CreatedAt.UTC().Format(time.RFC3339),
		}
	}
	reply(w, http.StatusOK, map[string]any{"tickets": out})
}

func (s *Server) setStatus(ctx context.Context, w http.ResponseWriter, r *http.Request, vendor, _ string) {
	var in struct{ Status string }
	if !read(w, r, &in) {
		return
	}
	if !slices.Contains(statuses, in.Status) {
		reply(w, http.StatusBadRequest, map[string]string{"error": "unknown status"})
		return
	}
	if err := s.Store.SetTicketStatus(ctx, vendor, r.PathValue("number"), in.Status); err != nil {
		fail(w, err)
		return
	}
	reply(w, http.StatusOK, map[string]bool{"ok": true})
}
