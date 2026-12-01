package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/proto"

	pb "github.com/voicecrm/voicecrm/gen/go/voicecrm/v1"
	"github.com/voicecrm/voicecrm/services/reviews/directory"
	"github.com/voicecrm/voicecrm/services/reviews/engine"
	"github.com/voicecrm/voicecrm/services/reviews/fraud"
	"github.com/voicecrm/voicecrm/services/reviews/store"
)

var now = time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)

func client(t *testing.T) pb.ReviewsServiceClient {
	return clientWith(t, directory.Static(shopB(map[string]map[string]bool{"b": {"boss": true}})))
}

// shopB is a directory that lists only branch "b".
func shopB(staff map[string]map[string]bool) fraud.Directory {
	return fraud.Directory{Staff: staff, Owner: map[string]string{"b": "vendor"}}
}

func clientWith(t *testing.T, dir directory.Source) pb.ReviewsServiceClient {
	ln := bufconn.Listen(1 << 20)
	srv := grpc.NewServer()
	pb.RegisterReviewsServiceServer(srv, &Server{
		Store: store.NewMemory(), Config: engine.DefaultConfig(), Now: func() time.Time { return now },
		Directory: dir,
	})
	go func() { _ = srv.Serve(ln) }()
	t.Cleanup(srv.Stop)
	conn, err := grpc.NewClient("passthrough:///bufnet",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return ln.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewReviewsServiceClient(conn)
}

func said(kind pb.OpinionKind, aspect pb.Aspect, detail string) *pb.Opinion {
	return &pb.Opinion{Kind: kind, Aspect: aspect, Intensity: 1, Confidence: 1, Detail: detail}
}

func request(i int, caller string) *pb.SubmitSignalRequest {
	return &pb.SubmitSignalRequest{
		CallId: fmt.Sprint("call", i), BranchId: "b", CallerHash: caller,
		Opinions: []*pb.Opinion{said(pb.OpinionKind_OPINION_KIND_LIKED, pb.Aspect_ASPECT_STAFF, "helpful staff")},
		Rating:   5, RatingConfidence: 1, RatedBy: "test",
		CallSeconds: 60, HadSpeech: true,
		AtMs: uint64(now.Add(-time.Duration(i) * 24 * time.Hour).UnixMilli()),
	}
}

func TestSubmitReadAndReplay(t *testing.T) {
	c, ctx := client(t), context.Background()
	get := func() *pb.GetBranchRatingResponse {
		r, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"})
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := get(); r.Rating != nil || r.Votes != 0 || len(r.Distribution) != 5 {
		t.Fatalf("empty branch: %v", r)
	}
	for i := range 4 {
		if r, err := c.SubmitSignal(ctx, request(i, fmt.Sprint("p", i))); err != nil || !r.Counted {
			t.Fatal(r, err)
		}
	}
	if r := get(); r.Rating != nil || r.Votes != 4 {
		t.Fatalf("must be unrated at 4 votes: %v", r)
	}
	if r, err := c.SubmitSignal(ctx, request(9, "boss")); err != nil || r.Counted || r.ExcludedReason != fraud.ReasonStaff {
		t.Fatal(r, err)
	}
	if _, err := c.SubmitSignal(ctx, request(4, "p4")); err != nil {
		t.Fatal(err)
	}
	first := get()
	if first.Rating == nil || math.Abs(float64(first.GetRating())-4) > 1e-6 || first.Votes != 5 || first.Distribution[4] != 5 {
		t.Fatalf("got %v", first)
	}
	// Replaying the same event leaves the state unchanged.
	if _, err := c.SubmitSignal(ctx, request(4, "p4")); err != nil {
		t.Fatal(err)
	}
	re, err := c.Recompute(ctx, &pb.RecomputeRequest{BranchId: "b"})
	if err != nil || !proto.Equal(re.Rating, first) || !proto.Equal(get(), first) {
		t.Fatal(re, err)
	}
	_, err = c.SubmitSignal(ctx, request(4, "someone-else"))
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("reused call ID: %v", err)
	}
	list, err := c.ListVotes(ctx, &pb.ListVotesRequest{BranchId: "b"})
	if err != nil || len(list.Votes) != 5 {
		t.Fatal(list, err)
	}
}

func TestCallsWithoutOpinionsNeverPublishARating(t *testing.T) {
	c, ctx := client(t), context.Background()
	idea := said(pb.OpinionKind_OPINION_KIND_SUGGESTION, pb.Aspect_ASPECT_HOURS, "open earlier")
	for i := range 8 {
		r := request(i, fmt.Sprint("p", i))
		r.Opinions = []*pb.Opinion{idea}
		// Even a rating from the model cannot count with only a suggestion behind it.
		res, err := c.SubmitSignal(ctx, r)
		if err != nil || res.Counted || res.ExcludedReason != fraud.ReasonNoOpinion {
			t.Fatal(res, err)
		}
		// The owner still hears it.
		if res.OwnerConclusion != "Customer feedback. Suggested: open earlier." {
			t.Fatalf("conclusion %q", res.OwnerConclusion)
		}
	}
	got, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"})
	if err != nil || got.Rating != nil || got.Votes != 0 {
		t.Fatal(got, err)
	}
}

func TestDailyDigest(t *testing.T) {
	c, ctx := client(t), context.Background()
	for i, caller := range []string{"secret-hash-1", "secret-hash-2"} {
		r := request(i, caller)
		r.AtMs = uint64(now.Add(-time.Hour).UnixMilli())
		if _, err := c.SubmitSignal(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	day := now.Add(-time.Hour).Add(5*time.Hour + 30*time.Minute).Format(time.DateOnly)
	got, err := c.GetDailyDigest(ctx, &pb.GetDailyDigestRequest{BranchId: "b", Date: day})
	if err != nil || got.Calls != 2 || got.Callers != 2 || got.SpokenText != "Feedback calls on 1 Jun: 2. Liked: staff 2." {
		t.Fatal(got, err)
	}
	if len(got.Items) != 1 || got.Items[0].Aspect != pb.Aspect_ASPECT_STAFF || got.Items[0].Callers != 2 {
		t.Fatal(got.Items)
	}
	if strings.Contains(got.String(), "secret") {
		t.Fatalf("digest leaks callers: %v", got)
	}
	if _, err := c.GetDailyDigest(ctx, &pb.GetDailyDigestRequest{BranchId: "b", Date: "yesterday"}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
}

// Without staff numbers and owners, no rating or summary may be produced.
func TestDirectoryOutageFailsClosed(t *testing.T) {
	down := true
	c, ctx := clientWith(t, func(context.Context) (fraud.Directory, error) {
		if down {
			return fraud.Directory{}, errors.New("crm down")
		}
		return shopB(nil), nil
	}), context.Background()
	_, err := c.SubmitSignal(ctx, request(1, "p"))
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("submit: %v", err)
	}
	if _, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("rating: %v", err)
	}
	if _, err := c.GetDailyDigest(ctx, &pb.GetDailyDigestRequest{BranchId: "b", Date: "2026-05-31"}); status.Code(err) != codes.Unavailable {
		t.Fatalf("digest: %v", err)
	}
	// Retrying after recovery succeeds, and the call is stored once.
	down = false
	if res, err := c.SubmitSignal(ctx, request(1, "p")); err != nil || !res.Counted {
		t.Fatal(res, err)
	}
	if got, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"}); err != nil || got.Votes != 1 {
		t.Fatal(got, err)
	}
}

// A wrong or stale branch ID must not leave a vote behind.
func TestUnknownBranchIsRejectedAndNotStored(t *testing.T) {
	listed := false
	c, ctx := clientWith(t, func(context.Context) (fraud.Directory, error) {
		if listed {
			return shopB(nil), nil
		}
		return fraud.Directory{}, nil
	}), context.Background()
	if _, err := c.SubmitSignal(ctx, request(1, "p")); status.Code(err) != codes.NotFound {
		t.Fatalf("unknown branch: %v", err)
	}
	// Even once the branch exists, the rejected call is not there.
	listed = true
	if got, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"}); err != nil || got.Votes != 0 {
		t.Fatal(got, err)
	}
}

func TestBatchRatingsMatchSingleOnes(t *testing.T) {
	c, ctx := client(t), context.Background()
	for i := range 5 {
		if _, err := c.SubmitSignal(ctx, request(i, fmt.Sprint("p", i))); err != nil {
			t.Fatal(err)
		}
	}
	one, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{BranchId: "b"})
	if err != nil {
		t.Fatal(err)
	}
	many, err := c.GetBranchRatings(ctx, &pb.GetBranchRatingsRequest{BranchIds: []string{"b", "quiet"}})
	if err != nil || len(many.Ratings) != 2 || !proto.Equal(many.Ratings["b"], one) || many.Ratings["quiet"].Votes != 0 {
		t.Fatal(many, err)
	}
	if _, err := c.GetBranchRatings(ctx, &pb.GetBranchRatingsRequest{BranchIds: make([]string, 1001)}); status.Code(err) != codes.InvalidArgument {
		t.Fatal(err)
	}
}

func TestValidation(t *testing.T) {
	c, ctx := client(t), context.Background()
	nan := float32(math.NaN())
	for name, edit := range map[string]func(*pb.SubmitSignalRequest){
		"no call id":        func(r *pb.SubmitSignalRequest) { r.CallId = "" },
		"no branch":         func(r *pb.SubmitSignalRequest) { r.BranchId = "" },
		"rating 6":          func(r *pb.SubmitSignalRequest) { r.Rating = 6 },
		"confidence 2":      func(r *pb.SubmitSignalRequest) { r.RatingConfidence = 2 },
		"rating, no source": func(r *pb.SubmitSignalRequest) { r.RatedBy = "" },
		"rating NaN":        func(r *pb.SubmitSignalRequest) { r.RatingConfidence = nan },
		"no kind":           func(r *pb.SubmitSignalRequest) { r.Opinions[0].Kind = 0 },
		"no aspect":         func(r *pb.SubmitSignalRequest) { r.Opinions[0].Aspect = 0 },
		"unknown aspect":    func(r *pb.SubmitSignalRequest) { r.Opinions[0].Aspect = 99 },
		"intensity 2":       func(r *pb.SubmitSignalRequest) { r.Opinions[0].Intensity = 2 },
		"confidence NaN":    func(r *pb.SubmitSignalRequest) { r.Opinions[0].Confidence = nan },
		"phone in detail":   func(r *pb.SubmitSignalRequest) { r.Opinions[0].Detail = "call 98765 43210" },
		"Hindi digits":      func(r *pb.SubmitSignalRequest) { r.Opinions[0].Detail = "९८७६५४३२१०" },
		"detail too long":   func(r *pb.SubmitSignalRequest) { r.Opinions[0].Detail = strings.Repeat("a", 81) },
		"too many opinions": func(r *pb.SubmitSignalRequest) { r.Opinions = make([]*pb.Opinion, 21) },
		"no time":           func(r *pb.SubmitSignalRequest) { r.AtMs = 0 },
		"time in future":    func(r *pb.SubmitSignalRequest) { r.AtMs = uint64(now.Add(time.Hour).UnixMilli()) },
		"time overflowed":   func(r *pb.SubmitSignalRequest) { r.AtMs = math.MaxUint64 },
	} {
		r := request(0, "p")
		edit(r)
		if _, err := c.SubmitSignal(ctx, r); status.Code(err) != codes.InvalidArgument {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := c.GetBranchRating(ctx, &pb.GetBranchRatingRequest{}); status.Code(err) != codes.InvalidArgument {
		t.Errorf("empty branch id: %v", err)
	}
}
