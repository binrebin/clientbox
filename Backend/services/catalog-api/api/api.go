// Package api serves the public, read-only shop catalog used by the website and
// the phone apps. It returns aggregates only: no caller, vote or ticket data.
package api

import (
	"cmp"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"math"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

// Shop matches the Shop type in WebFrontend/catalog/lib/shops.ts.
type Shop struct {
	Slug      string   `json:"slug"`
	QRCode    string   `json:"qrCode"`
	Name      string   `json:"name"`
	Category  string   `json:"category"`
	Locality  string   `json:"locality"`
	Region    string   `json:"region"`
	Lat       float64  `json:"lat"`
	Lng       float64  `json:"lng"`
	Phone     *string  `json:"phone"`
	Languages []string `json:"languages"`
	Rating    *float64 `json:"rating"`
	Votes     uint32   `json:"votes"`
	// Ticket statistics are not computed yet, so they are always null.
	ResolutionRate   *float64 `json:"resolutionRate"`
	MedianCloseHours *float64 `json:"medianCloseHours"`
	UpdatedAt        string   `json:"updatedAt"`
	Sample           bool     `json:"sample"`

	branchID string
}

// Nearby is a shop and how far it is.
type Nearby struct {
	Shop
	DistanceKm float64 `json:"distanceKm"`
}

const (
	rpcTimeout   = 5 * time.Second
	ratingBatch  = 1000
	defaultLimit = 20
	maxLimit     = 100
)

// Server is the catalog API.
type Server struct {
	CRM     pb.CrmServiceClient
	Reviews pb.ReviewsServiceClient
	// Routing lends pool numbers. Nil turns reservations off.
	Routing pb.CallRoutingServiceClient
	// ClientKey is a secret that turns a client address into an opaque key.
	ClientKey []byte
	// ProxyToken lets the web server name the real client. Empty trusts nobody.
	ProxyToken string
	// TTL is how long one catalog snapshot is served.
	TTL time.Duration
	Now func() time.Time

	mu      sync.Mutex
	shops   []Shop
	fetched time.Time
}

// Shops returns the current catalog. If the CRM or reviews cannot be read it
// returns an error: stale or partly rated data is never served.
func (s *Server) Shops(ctx context.Context) ([]Shop, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.shops != nil && s.Now().Sub(s.fetched) < s.TTL {
		return s.shops, nil
	}
	ctx, cancel := context.WithTimeout(ctx, rpcTimeout)
	defer cancel()
	res, err := s.CRM.ListPublicShops(ctx, &pb.ListPublicShopsRequest{})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(res.GetShops()))
	for i, p := range res.GetShops() {
		ids[i] = p.GetBranchId()
	}
	ratings := map[string]*pb.GetBranchRatingResponse{}
	for batch := range slices.Chunk(ids, ratingBatch) {
		got, err := s.Reviews.GetBranchRatings(ctx, &pb.GetBranchRatingsRequest{BranchIds: batch})
		if err != nil {
			return nil, err
		}
		for id, r := range got.GetRatings() {
			ratings[id] = r
		}
	}
	out := make([]Shop, 0, len(ids))
	for _, p := range res.GetShops() {
		shop := Shop{
			Slug: p.GetSlug(), QRCode: p.GetQrCode(), Name: p.GetName(), Category: p.GetCategory(),
			Locality: p.GetLocality(), Region: p.GetRegion(), Lat: p.GetLat(), Lng: p.GetLng(),
			Languages: append([]string{}, p.GetLanguages()...), branchID: p.GetBranchId(),
			UpdatedAt: time.UnixMilli(int64(p.GetUpdatedAtMs())).UTC().Format(time.DateOnly),
		}
		if phone := p.GetPhone(); phone != "" {
			shop.Phone = &phone
		}
		if r := ratings[p.GetBranchId()]; r != nil {
			shop.Votes = r.GetVotes()
			if r.Rating != nil {
				v := math.Round(float64(r.GetRating())*100) / 100
				shop.Rating = &v
			}
		}
		out = append(out, shop)
	}
	s.shops, s.fetched = out, s.Now()
	return out, nil
}

// Ready reports whether the catalog can be read.
func (s *Server) Ready(ctx context.Context) error {
	_, err := s.Shops(ctx)
	return err
}

// Handler routes the API.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/shops", s.list)
	mux.HandleFunc("GET /v1/nearby", s.nearby)
	mux.HandleFunc("GET /v1/shops/{slug}", s.one(func(r *http.Request, shop Shop) bool {
		return shop.Slug == r.PathValue("slug")
	}))
	mux.HandleFunc("GET /v1/qr/{code}", s.one(func(r *http.Request, shop Shop) bool {
		return shop.QRCode == strings.ToLower(r.PathValue("code"))
	}))
	mux.HandleFunc("POST /v1/shops/{slug}/reservations", s.reserve)
	return mux
}

func reply(w http.ResponseWriter, code int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(body)
}

func fail(w http.ResponseWriter, code int, message string) {
	reply(w, code, map[string]string{"error": message})
}

func (s *Server) load(w http.ResponseWriter, r *http.Request) ([]Shop, bool) {
	shops, err := s.Shops(r.Context())
	if err != nil {
		slog.Warn("read catalog", "err", err)
		fail(w, http.StatusServiceUnavailable, "the catalog is unavailable, retry later")
		return nil, false
	}
	return shops, true
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	if shops, ok := s.load(w, r); ok {
		reply(w, http.StatusOK, map[string]any{"shops": shops})
	}
}

func (s *Server) find(w http.ResponseWriter, r *http.Request, match func(*http.Request, Shop) bool) (Shop, bool) {
	shops, ok := s.load(w, r)
	if !ok {
		return Shop{}, false
	}
	if i := slices.IndexFunc(shops, func(shop Shop) bool { return match(r, shop) }); i >= 0 {
		return shops[i], true
	}
	fail(w, http.StatusNotFound, "shop not found")
	return Shop{}, false
}

func (s *Server) one(match func(*http.Request, Shop) bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if shop, ok := s.find(w, r, match); ok {
			reply(w, http.StatusOK, shop)
		}
	}
}

// DistanceKm is the great-circle distance between two points.
func DistanceKm(lat1, lng1, lat2, lng2 float64) float64 {
	const rad = math.Pi / 180
	a := math.Pow(math.Sin((lat2-lat1)*rad/2), 2) +
		math.Cos(lat1*rad)*math.Cos(lat2*rad)*math.Pow(math.Sin((lng2-lng1)*rad/2), 2)
	return 2 * 6371 * math.Asin(math.Min(1, math.Sqrt(a)))
}

// nearby sorts by distance. The position is used and not kept. It sits in the
// query string, so a proxy in front must not log query strings.
func (s *Server) nearby(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lat, errLat := strconv.ParseFloat(q.Get("lat"), 64)
	lng, errLng := strconv.ParseFloat(q.Get("lng"), 64)
	if errLat != nil || errLng != nil || !(lat >= -90 && lat <= 90 && lng >= -180 && lng <= 180) {
		fail(w, http.StatusBadRequest, "lat and lng are required")
		return
	}
	limit := defaultLimit
	if n, err := strconv.Atoi(q.Get("limit")); err == nil && n > 0 {
		limit = min(n, maxLimit)
	}
	shops, ok := s.load(w, r)
	if !ok {
		return
	}
	out := make([]Nearby, len(shops))
	for i, shop := range shops {
		out[i] = Nearby{shop, math.Round(DistanceKm(lat, lng, shop.Lat, shop.Lng)*10) / 10}
	}
	slices.SortStableFunc(out, func(a, b Nearby) int { return cmp.Compare(a.DistanceKm, b.DistanceKm) })
	reply(w, http.StatusOK, map[string]any{"shops": out[:min(limit, len(out))]})
}

// clientKey identifies a client for the pool's rate limit. It comes from the
// connection's address, never from anything an ordinary client sends. Only a
// holder of ProxyToken (the web server) may name another address.
func (s *Server) clientKey(r *http.Request) string {
	address, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		address = r.RemoteAddr
	}
	token := r.Header.Get("X-Proxy-Token")
	if s.ProxyToken != "" && subtle.ConstantTimeCompare([]byte(token), []byte(s.ProxyToken)) == 1 {
		if ip := net.ParseIP(r.Header.Get("X-Client-IP")); ip != nil {
			address = ip.String()
		}
	}
	m := hmac.New(sha256.New, s.ClientKey)
	m.Write([]byte(address))
	return hex.EncodeToString(m.Sum(nil))
}

// reserve lends a pool number to a shop for one call (ADR 0014).
func (s *Server) reserve(w http.ResponseWriter, r *http.Request) {
	if s.Routing == nil {
		fail(w, http.StatusNotFound, "call reservations are not enabled")
		return
	}
	// A cross-site HTML form cannot send this type, so it cannot use up numbers.
	if !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		fail(w, http.StatusUnsupportedMediaType, "send application/json")
		return
	}
	shop, ok := s.find(w, r, func(r *http.Request, shop Shop) bool { return shop.Slug == r.PathValue("slug") })
	if !ok {
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), rpcTimeout)
	defer cancel()
	res, err := s.Routing.ReserveNumber(ctx, &pb.ReserveNumberRequest{BranchId: shop.branchID, ClientKey: s.clientKey(r)})
	switch status.Code(err) {
	case codes.OK:
		reply(w, http.StatusCreated, map[string]any{
			"number": res.GetNumber(), "dialWithinSeconds": res.GetDialWithinSeconds(),
		})
	case codes.ResourceExhausted:
		fail(w, http.StatusTooManyRequests, "too many requests, try again shortly")
	case codes.NotFound:
		fail(w, http.StatusNotFound, "shop not found")
	default:
		slog.Warn("reserve number", "err", err)
		fail(w, http.StatusServiceUnavailable, "all lines are busy, try again in a minute")
	}
}
