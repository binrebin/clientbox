package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
)

type fakeCRM struct {
	pb.CrmServiceClient
	err error
}

func (f *fakeCRM) ListPublicShops(context.Context, *pb.ListPublicShopsRequest, ...grpc.CallOption) (*pb.ListPublicShopsResponse, error) {
	return &pb.ListPublicShopsResponse{Shops: []*pb.PublicShop{
		{BranchId: "secret-branch-1", Slug: "far", QrCode: "farcode1", Name: "Far", Locality: "Chennai", Lat: 13.08, Lng: 80.27},
		{BranchId: "secret-branch-2", Slug: "near", QrCode: "nearcod1", Name: "Near", Locality: "Kochi", Lat: 9.93, Lng: 76.26, Phone: "+910000000000"},
	}}, f.err
}

type fakeReviews struct {
	pb.ReviewsServiceClient
	err error
}

func (f *fakeReviews) GetBranchRatings(context.Context, *pb.GetBranchRatingsRequest, ...grpc.CallOption) (*pb.GetBranchRatingsResponse, error) {
	rating := float32(3.7172413)
	return &pb.GetBranchRatingsResponse{Ratings: map[string]*pb.GetBranchRatingResponse{
		"secret-branch-2": {Rating: &rating, Votes: 5},
	}}, f.err
}

type fakeRouting struct {
	pb.CallRoutingServiceClient
	keys []string
	err  error
}

func (f *fakeRouting) ReserveNumber(_ context.Context, r *pb.ReserveNumberRequest, _ ...grpc.CallOption) (*pb.ReserveNumberResponse, error) {
	f.keys = append(f.keys, r.ClientKey)
	return &pb.ReserveNumberResponse{Number: "+910000000001", DialWithinSeconds: 30}, f.err
}

func server() (*Server, *fakeCRM, *fakeReviews) {
	crm, reviews := &fakeCRM{}, &fakeReviews{}
	return &Server{CRM: crm, Reviews: reviews, ClientKey: []byte("k"), TTL: time.Minute, Now: time.Now}, crm, reviews
}

func do(s *Server, method, path string, header map[string]string) (int, string) {
	r := httptest.NewRequest(method, path, strings.NewReader("{}"))
	for k, v := range header {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	s.Handler().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestReadsReturnPublicFieldsOnly(t *testing.T) {
	s, _, _ := server()
	for path, want := range map[string]int{
		"/v1/shops": 200, "/v1/shops/near": 200, "/v1/qr/NEARCOD1": 200,
		"/v1/shops/nope": 404, "/v1/qr/nope": 404, "/v1/nearby": 400, "/v1/nearby?lat=NaN&lng=1": 400,
	} {
		code, body := do(s, "GET", path, nil)
		if code != want || strings.Contains(body, "secret-branch") {
			t.Errorf("%s: %d %s", path, code, body)
		}
	}
	_, body := do(s, "GET", "/v1/shops/near", nil)
	var shop Shop
	if err := json.Unmarshal([]byte(body), &shop); err != nil || shop.Votes != 5 || *shop.Rating != 3.72 || *shop.Phone != "+910000000000" || shop.Sample {
		t.Fatal(body, err)
	}
	if !strings.Contains(body, `"resolutionRate":null`) || !strings.Contains(body, `"languages":[]`) {
		t.Fatalf("the website expects these exact shapes: %s", body)
	}
}

func TestNearbySortsByDistance(t *testing.T) {
	s, _, _ := server()
	_, body := do(s, "GET", "/v1/nearby?lat=10&lng=76.3&limit=1", nil)
	var got struct{ Shops []Nearby }
	if err := json.Unmarshal([]byte(body), &got); err != nil || len(got.Shops) != 1 || got.Shops[0].Slug != "near" || got.Shops[0].DistanceKm > 20 {
		t.Fatal(body, err)
	}
}

// A snapshot older than the TTL is never served when the source is down.
func TestOutageGives503NotStaleData(t *testing.T) {
	s, crm, reviews := server()
	now := time.Now()
	s.Now = func() time.Time { return now }
	if code, _ := do(s, "GET", "/v1/shops", nil); code != 200 {
		t.Fatal(code)
	}
	for _, broken := range []*error{&crm.err, &reviews.err} {
		now = now.Add(2 * time.Minute)
		*broken = errors.New("down")
		if code, _ := do(s, "GET", "/v1/shops", nil); code != http.StatusServiceUnavailable || s.Ready(context.Background()) == nil {
			t.Fatal(code)
		}
		*broken = nil
	}
}

func TestReservation(t *testing.T) {
	s, _, _ := server()
	path, json := "/v1/shops/near/reservations", map[string]string{"Content-Type": "application/json"}
	if code, _ := do(s, "POST", path, json); code != 404 {
		t.Fatalf("must be off by default: %d", code)
	}
	routing := &fakeRouting{}
	s.Routing, s.ProxyToken = routing, "token"
	if code, _ := do(s, "POST", path, map[string]string{"Content-Type": "text/plain"}); code != 415 {
		t.Fatalf("form post: %d", code)
	}
	with := func(extra map[string]string) {
		h := map[string]string{"Content-Type": "application/json"}
		for k, v := range extra {
			h[k] = v
		}
		if code, body := do(s, "POST", path, h); code != 201 || !strings.Contains(body, "+910000000001") {
			t.Fatal(code, body)
		}
	}
	with(nil)
	with(map[string]string{"X-Client-IP": "203.0.113.9"}) // no token: ignored
	with(map[string]string{"X-Client-IP": "203.0.113.9", "X-Proxy-Token": "wrong"})
	with(map[string]string{"X-Client-IP": "203.0.113.9", "X-Proxy-Token": "token"})
	k := routing.keys
	if len(k[0]) != 64 || k[0] != k[1] || k[0] != k[2] || k[0] == k[3] {
		t.Fatalf("only the web server may name a client: %v", k)
	}
	for grpcCode, want := range map[codes.Code]int{codes.ResourceExhausted: 429, codes.Unavailable: 503} {
		routing.err = status.Error(grpcCode, "x")
		if code, _ := do(s, "POST", path, json); code != want {
			t.Errorf("%v: %d", grpcCode, code)
		}
	}
}
